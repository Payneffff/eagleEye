"""
告警生成器

根据检测结果和告警规则，自动生成告警记录
"""

import time
import uuid
from typing import List, Dict, Any, Optional
from dataclasses import dataclass, asdict
from datetime import datetime


@dataclass
class AlertRecord:
    """告警记录"""
    alert_no: str              # 告警编号
    channel_id: int            # 通道ID
    channel_name: str          # 通道名称
    device_name: str           # 设备名称
    alert_type: str            # 告警类型
    alert_level: int           # 告警级别 (1-紧急 2-重要 3-一般 4-提示)
    alert_title: str           # 告警标题
    alert_content: str         # 告警内容详情
    confidence: float          # AI置信度
    snapshot_url: str          # 截图URL
    video_url: str             # 视频片段URL
    bbox: List[int]            # 检测框坐标 [x1, y1, x2, y2]
    location: str              # 位置描述
    status: int                # 状态 (0-待处理 1-已确认 2-已处理)
    created_at: str            # 创建时间


@dataclass
class AlertRule:
    """告警规则"""
    rule_id: int
    rule_name: str
    detect_types: List[str]   # 触发的检测类型
    channel_ids: List[int]    # 适用通道 (空=全部)
    confidence_min: float     # 最小置信度
    time_start: Optional[str] = None  # 生效开始时间
    time_end: Optional[str] = None    # 生效结束时间
    alert_level: int = 2      # 告警级别
    suppress_duration: int = 30  # 抑制时长(秒)，同一位置/类型不重复告警
    notify_internal: bool = True
    notify_websocket: bool = True
    notify_webhook: bool = False
    webhook_url: Optional[str] = None


class AlertGenerator:
    """告警生成器"""

    ALERT_TYPE_CONFIG = {
        'person_intrusion': {
            'title': '人员入侵检测',
            'level': 2,
            'template': '检测到人员在{location}区域活动，置信度{confidence:.0%}'
        },
        'helmet_missing': {
            'title': '未戴安全帽',
            'level': 3,
            'template': '{location}区域有人员未佩戴安全帽，置信度{confidence:.0%}'
        },
        'vest_missing': {
            'title': '未穿反光衣',
            'level': 3,
            'template': '{location}区域有人员未穿反光衣，置信度{confidence:.0%}'
        },
        'vehicle_detection': {
            'title': '车辆检测',
            'level': 3,
            'template': '{location}区域检测到车辆，置信度{confidence:.0%}'
        },
        'smoke_fire': {
            'title': '烟火预警',
            'level': 1,
            'template': '{location}区域检测到烟火迹象！置信度{confidence:.0%}'
        },
        'area_occupancy': {
            'title': '区域占用',
            'level': 3,
            'template': '{location}区域被占用'
        },
        'loitering': {
            'title': '徘徊滞留',
            'level': 2,
            'template': '检测到人员在{location}区域徘徊滞留'
        },
        'fall_detection': {
            'title': '跌倒检测',
            'level': 1,
            'template': '{location}区域检测到人员跌倒！置信度{confidence:.0%}'
        },
        'boundary_crossing': {
            'title': '越界检测',
            'level': 2,
            'template': '{location}区域检测到越界行为，置信度{confidence:.0%}'
        },
        'person_gathering': {
            'title': '人员聚集',
            'level': 2,
            'template': '{location}区域检测到人员聚集，置信度{confidence:.0%}'
        },
        'vehicle_parking': {
            'title': '车辆违停',
            'level': 3,
            'template': '{location}区域检测到违规停车，置信度{confidence:.0%}'
        },
        'face_recognition': {
            'title': '人脸识别',
            'level': 3,
            'template': '{location}区域检测到人脸，置信度{confidence:.0%}'
        },
    }

    def __init__(self):
        self.recent_alerts: Dict[str, float] = {}  # key=alert_key, value=timestamp
        self.rules: List[AlertRule] = []

    def load_rules(self, rules_data: List[Dict[str, Any]]):
        """加载告警规则"""
        self.rules = [
            AlertRule(
                rule_id=r.get('id', 0),
                rule_name=r.get('rule_name', ''),
                detect_types=r.get('detect_types', []),
                channel_ids=r.get('channel_ids', []),
                confidence_min=r.get('confidence_min', 0.5),
                time_start=r.get('time_start'),
                time_end=r.get('time_end'),
                alert_level=r.get('alert_level', 2),
                suppress_duration=r.get('suppress_duration', 30),
                notify_internal=r.get('notify_internal', 1) == 1,
                notify_websocket=r.get('notify_websocket', 1) == 1,
                notify_webhook=r.get('notify_webhook', 0) == 1,
                webhook_url=r.get('webhook_url')
            )
            for r in rules_data
        ]

    def _is_time_valid(self, rule: AlertRule) -> bool:
        """检查当前时间是否在规则生效时段内（支持跨午夜范围如22:00-06:00）"""
        if not rule.time_start or not rule.time_end:
            return True

        now = datetime.now().strftime('%H:%M')
        if rule.time_start <= rule.time_end:
            return rule.time_start <= now <= rule.time_end
        else:
            return now >= rule.time_start or now <= rule.time_end

    def _is_suppressed(self, channel_id: int, alert_type: str, bbox: List[int]) -> bool:
        """检查是否被抑制（短时间内不重复告警）"""
        for rule in self.rules:
            if alert_type in rule.detect_types:
                suppress_key = f"{channel_id}_{alert_type}_{bbox[0]}_{bbox[1]}"
                last_time = self.recent_alerts.get(suppress_key, 0)

                if time.time() - last_time < rule.suppress_duration:
                    return True

        return False

    def _mark_suppressed(self, channel_id: int, alert_type: str, bbox: List[int]):
        """标记为已抑制"""
        suppress_key = f"{channel_id}_{alert_type}_{bbox[0]}_{bbox[1]}"
        self.recent_alerts[suppress_key] = time.time()

        # 清理过期记录
        current_time = time.time()
        self.recent_alerts = {
            k: v for k, v in self.recent_alerts.items()
            if current_time - v < 300  # 保留5分钟内的记录
        }

    def generate(
        self,
        detection: Dict[str, Any],
        channel_id: int,
        channel_name: str = '',
        device_name: str = ''
    ) -> Optional[AlertRecord]:
        """
        根据检测结果生成告警

        Args:
            detection: 单个检测结果
            channel_id: 通道ID
            channel_name: 通道名称
            device_name: 设备名称

        Returns:
            告警记录，如果不符合规则则返回None
        """
        class_name = detection.get('class_name', '')
        confidence = detection.get('confidence', 0)
        bbox = detection.get('bbox', [])

        # 映射检测类型
        alert_type = self._map_detect_type(class_name)
        if not alert_type:
            return None

        # 查找匹配的规则
        matched_rule = self._find_matching_rule(alert_type, channel_id, confidence)
        if not matched_rule:
            return None

        # 时间有效性检查
        if not self._is_time_valid(matched_rule):
            return None

        # 抑制检查
        if len(bbox) == 4 and self._is_suppressed(channel_id, alert_type, bbox):
            return None

        # 获取配置
        config = self.ALERT_TYPE_CONFIG.get(alert_type, {})
        location = f'通道{channel_id}'

        # 生成告警内容
        content = config.get('template', '').format(
            location=location,
            confidence=confidence
        )

        # 标记抑制
        if len(bbox) == 4:
            self._mark_suppressed(channel_id, alert_type, bbox)

        now = datetime.now()

        return AlertRecord(
            alert_no=f"ALT{now.strftime('%Y%m%d%H%M%S')}{uuid.uuid4().hex[:6].upper()}",
            channel_id=channel_id,
            channel_name=channel_name or f'通道{channel_id}',
            device_name=device_name or f'设备',
            alert_type=alert_type,
            alert_level=config.get('level', matched_rule.alert_level),
            alert_title=config.get('title', alert_type),
            alert_content=content,
            confidence=confidence,
            snapshot_url=f'/snapshots/{channel_id}_{now.strftime("%Y%m%d%H%M%S")}.jpg',
            video_url=f'/recordings/{channel_id}_{now.strftime("%Y%m%d%H%M%S")}.mp4',
            bbox=bbox if len(bbox) == 4 else [0, 0, 0, 0],
            location=location,
            status=0,
            created_at=now.strftime('%Y-%m-%d %H:%M:%S')
        )

    def generate_batch(
        self,
        detections: List[Dict[str, Any]],
        channel_id: int,
        channel_name: str = '',
        device_name: str = ''
    ) -> List[AlertRecord]:
        """
        批量生成告警

        Returns:
            告警记录列表
        """
        alerts = []

        for det in detections:
            alert = self.generate(det, channel_id, channel_name, device_name)
            if alert:
                alerts.append(alert)

        return alerts

    def _map_detect_type(self, class_name: str) -> Optional[str]:
        """将模型类别映射到告警类型"""
        mapping = {
            'person': 'person_intrusion',
            'helmet_yes': None,       # 戴了安全帽不告警
            'helmet_no': 'helmet_missing',
            'vest_yes': None,         # 穿了反光衣不告警
            'vest_no': 'vest_missing',
            'car': 'vehicle_detection',
            'truck': 'vehicle_detection',
            'bus': 'vehicle_detection',
            'motorcycle': 'vehicle_detection',
            'bicycle': 'vehicle_detection',
            'fire': 'smoke_fire',
            'smoke': 'smoke_fire',
        }
        return mapping.get(class_name)

    def _find_matching_rule(
        self,
        alert_type: str,
        channel_id: int,
        confidence: float
    ) -> Optional[AlertRule]:
        """查找匹配的告警规则"""
        for rule in self.rules:
            if alert_type not in rule.detect_types:
                continue

            if rule.channel_ids and channel_id not in rule.channel_ids:
                continue

            if confidence < rule.confidence_min:
                continue

            return rule

        return None

    def get_statistics(self) -> Dict[str, Any]:
        """获取告警统计信息"""
        from collections import Counter

        type_counts = Counter()
        level_counts = {1: 0, 2: 0, 3: 0, 4: 0}

        for key in self.recent_alerts.keys():
            parts = key.split('_')
            if len(parts) >= 2:
                type_counts[parts[1]] += 1

        return {
            'recent_alert_count': len(self.recent_alerts),
            'by_type': dict(type_counts),
            'active_rules': len(self.rules),
            'level_distribution': level_counts
        }
