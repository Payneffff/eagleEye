"""
实时告警推送服务

通过WebSocket将AI检测结果和告警实时推送给前端
"""

import asyncio
import json
import time
import logging
from typing import Dict, Any, Set, List, Optional, Callable
from dataclasses import dataclass, field
from enum import Enum

logger = logging.getLogger(__name__)


class AlertPriority(Enum):
    """告警优先级"""
    EMERGENCY = 1    # 紧急（烟火、跌倒）
    HIGH = 2         # 重要（入侵）
    NORMAL = 3       # 一般（安全帽、反光衣）
    LOW = 4          # 提示（区域占用）


@dataclass
class AlertMessage:
    """告警消息"""
    alert_no: str
    alert_type: str
    channel_id: int
    channel_name: str
    title: str
    content: str
    level: int
    confidence: float
    snapshot_url: str
    bbox: List[int]
    timestamp: float

    def to_dict(self) -> Dict[str, Any]:
        return {
            'type': 'alert',
            'alert_no': self.alert_no,
            'alert_type': self.alert_type,
            'channel_id': self.channel_id,
            'channel_name': self.channel_name,
            'title': self.title,
            'content': self.content,
            'level': self.level,
            'confidence': round(self.confidence, 4),
            'snapshot_url': self.snapshot_url,
            'bbox': self.bbox,
            'timestamp': self.timestamp,
        }


@dataclass
class DetectionMessage:
    """检测消息(非告警，仅推送检测结果)"""
    channel_id: int
    detections: List[Dict[str, Any]]
    frame_timestamp: float
    inference_time_ms: float

    def to_dict(self) -> Dict[str, Any]:
        return {
            'type': 'detection',
            'channel_id': self.channel_id,
            'detections': self.detections,
            'frame_timestamp': self.frame_timestamp,
            'inference_time_ms': round(self.inference_time_ms, 2),
        }


@dataclass
class SystemMessage:
    """系统消息"""
    message_type: str  # 'status', 'error', 'info'
    content: str
    data: Dict[str, Any] = field(default_factory=dict)

    def to_dict(self) -> Dict[str, Any]:
        return {
            'type': 'system',
            'message_type': self.message_type,
            'content': self.content,
            'data': self.data,
            'timestamp': time.time(),
        }


class RealtimeAlertPusher:
    """
    实时告警推送服务

    功能：
    - WebSocket连接管理
    - 告警消息广播
    - 按通道/类型订阅过滤
    - 心跳保活
    - 推送统计
    """

    def __init__(self):
        self._connections: Dict[str, Set[asyncio.WebSocket]] = {
            'all': set(),          # 全部消息
            'alerts': set(),       # 仅告警
            'detections': set(),   # 仅检测结果
        }
        self._channel_subscribers: Dict[int, Set[asyncio.WebSocket]] = {}
        self._lock = asyncio.Lock()
        self._running = False

        # 统计
        self._stats = {
            'total_alerts_pushed': 0,
            'total_detections_pushed': 0,
            'peak_connections': 0,
            'current_connections': 0,
        }

        # 告警抑制 (同一位置/类型短时间内不重复推)
        self._recent_alerts: Dict[str, float] = {}
        self._suppress_duration = 10.0  # 秒

    async def start(self):
        """启动推送服务"""
        self._running = True
        logger.info("Real-time alert pusher started")

    async def stop(self):
        """停止推送服务"""
        self._running = False
        async with self._lock:
            for group in self._connections.values():
                for ws in list(group):
                    try:
                        await ws.close()
                    except Exception:
                        pass
                group.clear()
            self._channel_subscribers.clear()
        logger.info("Real-time alert pusher stopped")

    async def register(self, websocket: asyncio.WebSocket, subscription: str = 'all'):
        """
        注册WebSocket连接

        Args:
            websocket: WebSocket实例
            subscription: 订阅类型 ('all', 'alerts', 'detections')
        """
        async with self._lock:
            if subscription not in self._connections:
                self._connections[subscription] = set()
            self._connections[subscription].add(websocket)

            total = sum(len(s) for s in self._connections.values())
            if total > self._stats['peak_connections']:
                self._stats['peak_connections'] = total
            self._stats['current_connections'] = total

        logger.debug(f"WS connected ({subscription}), total connections: {total}")

    async def unregister(self, websocket: asyncio.WebSocket):
        """注销WebSocket连接"""
        async with self._lock:
            for group in self._connections.values():
                group.discard(websocket)
            for ch_set in self._channel_subscribers.values():
                ch_set.discard(websocket)

            total = sum(len(s) for s in self._connections.values())
            self._stats['current_connections'] = total

    async def subscribe_channel(self, websocket: asyncio.WebSocket, channel_id: int):
        """订阅特定通道的消息"""
        async with self._lock:
            if channel_id not in self._channel_subscribers:
                self._channel_subscribers[channel_id] = set()
            self._channel_subscribers[channel_id].add(websocket)

    async def push_alert(self, alert: AlertMessage):
        """推送告警消息"""
        if not self._running:
            return

        # 抑制检查
        suppress_key = f"{alert.channel_id}_{alert.alert_type}_{alert.bbox[0]}_{alert.bbox[1]}"
        now = time.time()
        last_time = self._recent_alerts.get(suppress_key, 0)
        if now - last_time < self._suppress_duration:
            return
        self._recent_alerts[suppress_key] = now

        # 清理过期记录
        self._recent_alerts = {k: v for k, v in self._recent_alerts.items() if now - v < 300}

        data = alert.to_dict()
        await self._broadcast(data, ['all', 'alerts'])
        self._stats['total_alerts_pushed'] += 1

    async def push_detection(self, detection: DetectionMessage):
        """推送检测结果"""
        if not self._running:
            return

        data = detection.to_dict()

        # 广播到全局订阅者
        await self._broadcast(data, ['all', 'detections'])

        # 广播到通道订阅者
        async with self._lock:
            subscribers = self._channel_subscribers.get(detection.channel_id, set()).copy()

        for ws in subscribers:
            try:
                await ws.send_json(data)
            except Exception as e:
                logger.debug(f"Send detection to subscriber failed: {e}")

        self._stats['total_detections_pushed'] += 1

    async def push_system_message(self, msg: SystemMessage):
        """推送系统消息"""
        data = msg.to_dict()
        await self._broadcast(data, ['all'])

    async def _broadcast(self, data: Dict, groups: List[str]):
        """向指定组广播消息"""
        targets = set()
        async with self._lock:
            for g in groups:
                targets.update(self._connections.get(g, set()))

        disconnected = []
        for ws in targets:
            try:
                await ws.send_json(data)
            except Exception as e:
                disconnected.append(ws)
                logger.debug(f"Broadcast failed: {e}")

        # 清理断开的连接
        if disconnected:
            async with self._lock:
                for ws in disconnected:
                    for group in self._connections.values():
                        group.discard(ws)

    def get_stats(self) -> Dict[str, Any]:
        """获取推送统计"""
        return {
            **self._stats,
            'active_subscriptions': {k: len(v) for k, v in self._connections.items()},
            'subscribed_channels': len(self._channel_subscribers),
        }
