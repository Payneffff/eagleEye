"""
视频流处理器

支持从 RTSP/RTMP/本地视频源实时提取帧并进行AI检测
- 多路并发流处理
- 帧率控制
- 断线自动重连
- 帧缓存队列
"""

import cv2
import time
import threading
import queue
import logging
from typing import Optional, Callable, Dict, Any, List
from dataclasses import dataclass, field
from enum import Enum

logger = logging.getLogger(__name__)


class StreamStatus(Enum):
    """流状态枚举"""
    CONNECTING = "connecting"
    RUNNING = "running"
    PAUSED = "paused"
    ERROR = "error"
    STOPPED = "stopped"


@dataclass
class FrameInfo:
    """帧信息"""
    frame: any  # numpy array (cv2 image)
    timestamp: float
    channel_id: int
    frame_number: int
    width: int
    height: int


@dataclass
class StreamConfig:
    """流配置"""
    channel_id: int
    source_url: str
    fps: float = 10.0  # 处理帧率(非原始帧率)
    max_retries: int = 5
    retry_interval: float = 3.0
    buffer_size: int = 10  # 帧缓存队列大小
    resize_width: Optional[int] = None  # 检测时缩放宽度(None=不缩放)
    enable_ai: bool = True


class VideoStreamProcessor:
    """
    视频流处理器

    支持多路并发视频流的帧提取和AI检测调度
    """

    def __init__(self):
        self._streams: Dict[int, 'StreamWorker'] = {}
        self._frame_callbacks: List[Callable[[FrameInfo], None]] = []
        self._detection_callbacks: List[Callable[[int, Dict[str, Any]], None]] = []
        self._running = False
        self._lock = threading.Lock()
        self._stats = {
            'total_frames': 0,
            'total_detections': 0,
            'errors': 0,
            'reconnects': 0,
        }

    def add_stream(self, config: StreamConfig) -> bool:
        """
        添加视频流

        Args:
            config: 流配置

        Returns:
            是否添加成功
        """
        with self._lock:
            if config.channel_id in self._streams:
                logger.warning(f"Channel {config.channel_id} already exists")
                return False

            worker = StreamWorker(config, self)
            self._streams[config.channel_id] = worker

            if self._running:
                worker.start()

            logger.info(f"Added stream: channel={config.channel_id}, url={config.source_url}")
            return True

    def remove_stream(self, channel_id: int) -> bool:
        """移除视频流"""
        with self._lock:
            worker = self._streams.pop(channel_id, None)
            if worker:
                worker.stop()
                logger.info(f"Removed stream: channel={channel_id}")
                return True
            return False

    def start(self):
        """启动所有流"""
        self._running = True
        with self._lock:
            for worker in self._streams.values():
                worker.start()
        logger.info(f"Started {len(self._streams)} streams")

    def stop(self):
        """停止所有流"""
        self._running = False
        with self._lock:
            for worker in self._streams.values():
                worker.stop()
        logger.info("Stopped all streams")

    def get_status(self) -> Dict[str, Any]:
        """获取所有流的状态"""
        statuses = {}
        with self._lock:
            for ch_id, worker in self._streams.items():
                statuses[ch_id] = {
                    'status': worker.status.value,
                    'source_url': worker.config.source_url,
                    'fps_actual': worker.fps_actual,
                    'total_frames': worker.frame_count,
                    'errors': worker.error_count,
                }
        return {
            **statuses,
            'global_stats': self._stats.copy(),
            'active_streams': len(self._streams),
        }

    def on_frame(self, callback: Callable[[FrameInfo], None]):
        """注册帧回调"""
        self._frame_callbacks.append(callback)

    def on_detection(self, callback: Callable[[int, Dict[str, Any]], None]):
        """注册检测结果回调"""
        self._detection_callbacks.append(callback)

    def _notify_frame(self, frame_info: FrameInfo):
        """通知帧回调"""
        for cb in self._frame_callbacks:
            try:
                cb(frame_info)
            except Exception as e:
                logger.error(f"Frame callback error: {e}")

    def _notify_detection(self, channel_id: int, result: Dict[str, Any]):
        """通知检测回调"""
        for cb in self._detection_callbacks:
            try:
                cb(channel_id, result)
            except Exception as e:
                logger.error(f"Detection callback error: {e}")


class StreamWorker:
    """单个流工作线程"""

    def __init__(self, config: StreamConfig, manager: VideoStreamProcessor):
        self.config = config
        self.manager = manager
        self.status = StreamStatus.STOPPED
        self.thread: Optional[threading.Thread] = None
        self.cap: Optional[cv2.VideoCapture] = None
        self.frame_queue: queue.Queue = queue.Queue(maxsize=config.buffer_size)
        self.frame_count = 0
        self.fps_actual = 0.0
        self.error_count = 0
        self._stop_event = threading.Event()
        self._last_frame_time = 0.0
        self._fps_samples: List[float] = []

    def start(self):
        """启动工作线程"""
        if self.status == StreamStatus.RUNNING:
            return

        self._stop_event.clear()
        self.thread = threading.Thread(target=self._run_loop, daemon=True, name=f"stream-{self.config.channel_id}")
        self.thread.start()
        logger.info(f"Stream {self.config.channel_id} starting...")

    def stop(self):
        """停止工作线程"""
        self._stop_event.set()
        self.status = StreamStatus.STOPPED
        if self.cap:
            self.cap.release()
            self.cap = None
        if self.thread and self.thread.is_alive():
            self.thread.join(timeout=5)
        logger.info(f"Stream {self.config.channel_id} stopped")

    def get_latest_frame(self, timeout: float = 1.0) -> Optional[FrameInfo]:
        """获取最新帧（阻塞）"""
        try:
            return self.frame_queue.get(timeout=timeout)
        except queue.Empty:
            return None

    def _run_loop(self):
        """主运行循环"""
        retry_count = 0

        while not self._stop_event.is_set() and retry_count < self.config.max_retries:
            try:
                self._connect()
                self._process_loop()
                break  # 正常退出
            except Exception as e:
                self.error_count += 1
                self.manager._stats['errors'] += 1
                self.status = StreamStatus.ERROR
                logger.error(f"Stream {self.config.channel_id} error: {e}")

                if retry_count < self.config.max_retries - 1:
                    retry_count += 1
                    self.manager._stats['reconnects'] += 1
                    time.sleep(self.config.retry_interval)
                else:
                    logger.error(f"Stream {self.config.channel_id} max retries exceeded")
                    break

    def _connect(self):
        """连接视频源"""
        self.status = StreamStatus.CONNECTING
        logger.info(f"Connecting to {self.config.source_url}...")

        self.cap = cv2.VideoCapture(self.config.source_url)

        if not self.cap.isOpened():
            raise ConnectionError(f"Cannot open video source: {self.config.source_url}")

        # 设置缓冲区大小
        self.cap.set(cv2.CAP_PROP_BUFFERSIZE, 3)

        # 获取视频信息
        width = int(self.cap.get(cv2.CAP_PROP_FRAME_WIDTH))
        height = int(self.cap.get(cv2.CAP_PROP_FRAME_HEIGHT))
        original_fps = self.cap.get(cv2.CAP_PROP_FPS) or 25.0

        logger.info(
            f"Connected: ch={self.config.channel_id}, "
            f"resolution={width}x{height}, fps={original_fps:.1f}"
        )

        self.status = StreamStatus.RUNNING
        retry_count = 0

    def _process_loop(self):
        """帧处理循环"""
        frame_interval = 1.0 / self.config.fps if self.config.fps > 0 else 0.1

        while not self._stop_event.is_set():
            loop_start = time.time()

            ret, frame = self.cap.read()
            if not ret:
                logger.warning(f"Stream {self.config.channel_id} read failed")
                raise ConnectionError("Frame read failure")

            self.frame_count += 1
            self.manager._stats['total_frames'] += 1

            # 可选：调整尺寸用于检测
            process_frame = frame
            if self.config.resize_width:
                ratio = self.config.resize_width / frame.shape[1]
                process_frame = cv2.resize(frame, (self.config.resize_width, int(frame.shape[0] * ratio)))

            frame_info = FrameInfo(
                frame=process_frame,
                timestamp=time.time(),
                channel_id=self.config.channel_id,
                frame_number=self.frame_count,
                width=process_frame.shape[1],
                height=process_frame.shape[0],
            )

            # 放入队列（如果满了就丢弃旧帧）
            if self.frame_queue.full():
                try:
                    self.frame_queue.get_nowait()
                except queue.Empty:
                    pass
            self.frame_queue.put(frame_info)

            # 通知帧回调
            self.manager._notify_frame(frame_info)

            # FPS 计算
            now = time.time()
            self._fps_samples.append(now)
            if len(self._fps_samples) > 30:
                self._fps_samples.pop(0)
            if len(self._fps_samples) >= 2:
                elapsed = self._fps_samples[-1] - self._fps_samples[0]
                self.fps_actual = (len(self._fps_samples) - 1) / elapsed if elapsed > 0 else 0

            # 帧率控制
            elapsed = time.time() - loop_start
            sleep_time = frame_interval - elapsed
            if sleep_time > 0:
                time.sleep(sleep_time)


def create_rtsp_url(ip: str, port: int = 554, username: str = '', password: str = '', path: str = '/cam/realmonitor?channel=1&subtype=0') -> str:
    """构建RTSP URL"""
    if username and password:
        return f"rtsp://{username}:{password}@{ip}:{port}{path}"
    return f"rtsp://{ip}:{port}{path}"
