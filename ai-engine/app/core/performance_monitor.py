"""
性能监控器

实时监控AI引擎的推理性能、GPU使用率、内存占用等指标
"""

import time
import threading
import logging
import psutil
from typing import Dict, Any, List, Optional, Callable
from dataclasses import dataclass, field
from collections import deque

logger = logging.getLogger(__name__)


@dataclass
class MetricPoint:
    """单个数据点"""
    timestamp: float
    value: float
    tags: Dict[str, str] = field(default_factory=dict)


@dataclass
class PerformanceStats:
    """性能统计"""
    count: int = 0
    total: float = 0.0
    min_val: float = float('inf')
    max_val: float = 0.0
    avg: float = 0.0
    p50: float = 0.0
    p95: float = 0.0
    p99: float = 0.0


class MetricsCollector:
    """指标收集器"""

    def __init__(self, max_points: int = 10000):
        self._metrics: Dict[str, deque] = {}
        self._max_points = max_points
        self._lock = threading.Lock()

    def record(self, metric_name: str, value: float, **tags):
        """记录一个指标点"""
        point = MetricPoint(timestamp=time.time(), value=value, tags=tags)

        with self._lock:
            if metric_name not in self._metrics:
                self._metrics[metric_name] = deque(maxlen=self._max_points)
            self._metrics[metric_name].append(point)

    def get_stats(self, metric_name: str, window_seconds: float = 60.0) -> PerformanceStats:
        """
        获取指定时间窗口内的统计信息

        Args:
            metric_name: 指标名称
            window_seconds: 时间窗口(秒)

        Returns:
            性能统计对象
        """
        now = time.time()
        cutoff = now - window_seconds

        with self._lock:
            points = [
                p.value for p in self._metrics.get(metric_name, [])
                if p.timestamp >= cutoff
            ]

        if not points:
            return PerformanceStats()

        sorted_points = sorted(points)
        n = len(sorted_points)

        return PerformanceStats(
            count=n,
            total=sum(sorted_points),
            min_val=sorted_points[0],
            max_val=sorted_points[-1],
            avg=sum(sorted_points) / n,
            p50=self._percentile(sorted_points, 50),
            p95=self._percentile(sorted_points, 95),
            p99=self._percentile(sorted_points, 99),
        )

    def get_recent(self, metric_name: str, limit: int = 100) -> List[Dict]:
        """获取最近的指标数据"""
        with self._lock:
            points = list(self._metrics.get(metric_name, []))[-limit:]

        return [
            {'timestamp': p.timestamp, 'value': p.value, **p.tags}
            for p in points
        ]

    def list_metrics(self) -> List[str]:
        """列出所有已注册的指标名称"""
        with self._lock:
            return list(self._metrics.keys())

    @staticmethod
    def _percentile(sorted_data: List[float], percentile: float) -> float:
        if not sorted_data:
            return 0.0
        k = (len(sorted_data) - 1) * (percentile / 100)
        f = int(k)
        c = f + 1 if f + 1 < len(sorted_data) else f
        return sorted_data[f] + (k - f) * (sorted_data[c] - sorted_data[f])


class PerformanceMonitor:
    """
    性能监控器

    监控指标：
    - inference_time_ms: 单次推理耗时(ms)
    - preprocess_time_ms: 预处理耗时(ms)
    - postprocess_time_ms: 后处理耗时(ms)
    - fps: 实际处理帧率
    - gpu_utilization: GPU利用率(%)
    - gpu_memory_mb: GPU显存使用(MB)
    - cpu_percent: CPU使用率(%)
    - memory_mb: 系统内存使用(MB)
    - detection_count: 检测目标数量
    - alert_count: 告警生成数量
    - queue_size: 待处理队列大小
    """

    def __init__(self):
        self.metrics = MetricsCollector()
        self._running = False
        self._monitor_thread: Optional[threading.Thread] = None
        self._callbacks: List[Callable[[Dict], None]] = []
        self._alert_thresholds: Dict[str, tuple] = {
            'inference_time_ms': (100, 'HIGH'),  # >100ms 高延迟告警
            'gpu_memory_mb': (8000, 'WARN'),     # >8GB 显存警告
            'queue_size': (20, 'WARN'),          # >20 队列积压
        }

    def start(self, interval: float = 5.0):
        """启动系统资源监控线程"""
        self._running = True
        self._monitor_thread = threading.Thread(
            target=self._monitor_loop,
            args=(interval,),
            daemon=True,
            name='perf-monitor'
        )
        self._monitor_thread.start()
        logger.info("Performance monitor started")

    def stop(self):
        """停止监控"""
        self._running = False
        if self._monitor_thread and self._monitor_thread.is_alive():
            self._monitor_thread.join(timeout=3)
        logger.info("Performance monitor stopped")

    def record_inference(self, duration_ms: float, channel_id: int = 0, model: str = ''):
        """记录推理耗时"""
        self.metrics.record('inference_time_ms', duration_ms, channel=str(channel_id), model=model)

    def record_preprocess(self, duration_ms: float):
        """记录预处理耗时"""
        self.metrics.record('preprocess_time_ms', duration_ms)

    def record_postprocess(self, duration_ms: float):
        """记录后处理耗时"""
        self.metrics.record('postprocess_time_ms', duration_ms)

    def record_detection(self, count: int, channel_id: int = 0):
        """记录检测数量"""
        self.metrics.record('detection_count', float(count), channel=str(channel_id))

    def record_alert(self, count: int = 1):
        """记录告警数量"""
        self.metrics.record('alert_count', float(count))

    def record_queue_size(self, size: int):
        """记录队列大小"""
        self.metrics.record('queue_size', float(size))

    def on_alert(self, callback: Callable[[Dict], None]):
        """注册阈值告警回调"""
        self._callbacks.append(callback)

    def get_dashboard(self) -> Dict[str, Any]:
        """
        获取仪表盘数据（供前端展示）

        Returns:
            包含所有关键指标的汇总数据
        """
        # 推理性能
        inf_stats = self.metrics.get_stats('inference_time_ms', 300)
        pre_stats = self.metrics.get_stats('preprocess_time_ms', 300)
        post_stats = self.metrics.get_stats('postprocess_time_ms', 300)

        # 检测统计
        det_stats = self.metrics.get_stats('detection_count', 300)
        alert_stats = self.metrics.get_stats('alert_count', 300)

        # FPS 计算
        fps_stats = self.metrics.get_stats('fps', 30)
        current_fps = round(fps_stats.avg, 1) if fps_stats.count > 0 else 0.0

        # 系统资源
        cpu_stats = self.metrics.get_stats('cpu_percent', 60)
        mem_stats = self.metrics.get_stats('memory_mb', 60)
        gpu_mem_stats = self.metrics.get_stats('gpu_memory_mb', 60)
        gpu_util_stats = self.metrics.get_stats('gpu_utilization', 60)

        return {
            'timestamp': time.time(),
            'performance': {
                'inference': {
                    'avg_ms': round(inf_stats.avg, 2),
                    'p99_ms': round(inf_stats.p99, 2),
                    'min_ms': round(inf_stats.min_val, 2),
                    'max_ms': round(inf_stats.max_val, 2),
                    'total_calls': inf_stats.count,
                },
                'preprocess_avg_ms': round(pre_stats.avg, 2),
                'postprocess_avg_ms': round(post_stats.avg, 2),
                'current_fps': current_fps,
            },
            'detection': {
                'total_detections': int(det_stats.total),
                'avg_per_frame': round(det_stats.avg, 2),
                'total_alerts': int(alert_stats.total),
            },
            'resources': {
                'cpu_percent': round(cpu_stats.avg, 1) if cpu_stats.count > 0 else 0,
                'memory_mb': round(mem_stats.avg, 1) if mem_stats.count > 0 else 0,
                'gpu_memory_mb': round(gpu_mem_stats.avg, 1) if gpu_mem_stats.count > 0 else 0,
                'gpu_utilization': round(gpu_util_stats.avg, 1) if gpu_util_stats.count > 0 else 0,
            },
            'health': {
                'latency_ok': inf_stats.p99 < 100 if inf_stats.count > 0 else True,
                'status': 'healthy' if (inf_stats.p99 < 100 or inf_stats.count == 0) else 'degraded',
            }
        }

    def _monitor_loop(self, interval: float):
        """系统资源采集循环"""
        while self._running:
            try:
                # CPU和内存
                cpu = psutil.cpu_percent(interval=None)
                mem = psutil.virtual_memory()

                self.metrics.record('cpu_percent', float(cpu))
                self.metrics.record('memory_mb', float(mem.used / (1024 * 1024)))

                # 尝试获取GPU信息
                try:
                    import pynvml
                    pynvml.nvmlInit()
                    handle = pynvml.nvmlDeviceGetHandleByIndex(0)

                    util = pynvml.nvmlDeviceGetUtilizationRates(handle)
                    mem_info = pynvml.nvmlDeviceMemoryInfo(handle)

                    self.metrics.record('gpu_utilization', float(util.gpu))
                    self.metrics.record('gpu_memory_mb', float(mem_info.used / (1024 * 1024)))

                    pynvml.nvmlShutdown()
                except ImportError:
                    pass
                except Exception as e:
                    logger.debug(f"GPU metrics unavailable: {e}")

                # 检查阈值告警
                self._check_alerts()

            except Exception as e:
                logger.error(f"Monitor loop error: {e}")

            time.sleep(interval)

    def _check_alerts(self):
        """检查是否触发告警阈值"""
        for metric_name, (threshold, level) in self._alert_thresholds.items():
            stats = self.metrics.get_stats(metric_name, 60)
            if stats.count > 0 and stats.max_val > threshold:
                alert_data = {
                    'metric': metric_name,
                    'current_value': round(stats.max_val, 2),
                    'threshold': threshold,
                    'level': level,
                    'timestamp': time.time(),
                }
                for cb in self._callbacks:
                    try:
                        cb(alert_data)
                    except Exception:
                        pass
