"""
目标跟踪器

基于SORT/ByteTrack算法的轻量级多目标跟踪
用于跨帧关联同一目标，支持轨迹ID分配和丢失恢复
"""

import numpy as np
from typing import List, Dict, Any, Optional, Tuple
from dataclasses import dataclass, field
import logging

logger = logging.getLogger(__name__)


@dataclass
class Track:
    """单个目标轨迹"""
    track_id: int
    bbox: List[float]  # [x1, y1, x2, y2]
    class_id: int
    class_name: str
    confidence: float
    age: int = 0  # 存在帧数
    hits: int = 0  # 匹配成功次数
    misses: int = 0  # 连续未匹配次数
    last_seen: float = 0.0
    velocity: Optional[List[float]] = None  # [vx, vy, vw, vh]
    features: Optional[np.ndarray] = None  # 外观特征(可选)

    @property
    def is_confirmed(self) -> bool:
        return self.hits >= 3

    @property
    def is_deleted(self) -> bool:
        return self.misses >= 30 or (self.age > 30 and not self.is_confirmed)

    def predict(self) -> List[float]:
        """预测下一帧位置（基于速度）"""
        if self.velocity is None:
            return self.bbox
        x1, y1, x2, y2 = self.bbox
        vx, vy, vw, vh = self.velocity
        return [
            max(0, x1 + vx), max(0, y1 + vy),
            x2 + vx + vw, y2 + vy + vh,
        ]

    def update(self, bbox: List[float], confidence: float):
        """更新位置"""
        old_x1, old_y1, old_x2, old_y2 = self.bbox
        new_x1, new_y1, new_x2, new_y2 = bbox

        # 计算速度
        self.velocity = [
            new_x1 - old_x1,
            new_y1 - old_y1,
            (new_x2 - new_x1) - (old_x2 - old_x1),
            (new_y2 - new_y1) - (old_y2 - old_y1),
        ]

        self.bbox = bbox
        self.confidence = confidence
        self.age += 1
        self.hits += 1
        self.misses = 0


class MultiObjectTracker:
    """
    多目标跟踪器

    功能：
    - 基于IoU的匈牙利匹配
    - 轨迹创建、更新、删除管理
    - 轨迹ID持久化
    - 速度预测辅助匹配
    """

    def __init__(
        self,
        iou_threshold: float = 0.3,
        min_hits_to_confirm: int = 3,
        max_age: int = 30,
        max_misses: int = 10,
        min_detection_confidence: float = 0.3,
    ):
        self.iou_threshold = iou_threshold
        self.min_hits = min_hits_to_confirm
        self.max_age = max_age
        self.max_misses = max_misses
        self.min_confidence = min_detection_confidence

        self.tracks: Dict[int, Track] = {}
        self._next_id = 1
        self.frame_count = 0

    def update(
        self,
        detections: List[Dict[str, Any]],
        timestamp: Optional[float] = None,
    ) -> List[Dict[str, Any]]:
        """
        更新跟踪器，返回带track_id的检测结果

        Args:
            detections: 检测结果列表 [{'bbox': [x,y,x,y,w,h?], 'class_id': int, 'class_name': str, 'confidence': float}]
            timestamp: 当前时间戳

        Returns:
            带track_id的检测结果列表
        """
        if timestamp is None:
            import time
            timestamp = time.time()

        self.frame_count += 1

        # 过滤低置信度检测
        valid_dets = [
            d for d in detections
            if d.get('confidence', 0) >= self.min_confidence
        ]

        if len(valid_dets) == 0 and len(self.tracks) == 0:
            return []

        # 预测所有现有轨迹的位置
        for track in self.tracks.values():
            track.predict()
            track.misses += 1
            track.last_seen = timestamp

        # 计算检测与轨迹之间的IoU矩阵
        matched_det_indices, matched_track_indices = self._match_detections(valid_dets)

        # 更新匹配到的轨迹
        for det_idx, track_idx in zip(matched_det_indices, matched_track_indices):
            det = valid_dets[det_idx]
            track = self.tracks.get(track_idx)
            if track:
                bbox = det['bbox']
                if len(bbox) == 4:
                    track.update(bbox, det['confidence'])

        # 为未匹配的检测创建新轨迹
        unmatched_dets = set(range(len(valid_dets))) - set(matched_det_indices)
        for det_idx in unmatched_dets:
            det = valid_dets[det_idx]
            new_track = Track(
                track_id=self._next_id,
                bbox=det['bbox'],
                class_id=det.get('class_id', 0),
                class_name=det.get('class_name', 'unknown'),
                confidence=det['confidence'],
                last_seen=timestamp,
            )
            self.tracks[self._next_id] = new_track
            self._next_id += 1

        # 删除过期轨迹
        to_delete = [
            tid for tid, t in self.tracks.items()
            if t.is_deleted or t.misses > self.max_misses
        ]
        for tid in to_delete:
            del self.tracks[tid]

        # 构建输出：将track_id附加到检测结果上
        results = []
        for det in detections:
            output = dict(det)
            best_tid = self._find_best_track(det['bbox'])
            output['track_id'] = best_tid
            results.append(output)

        return results

    def _match_detections(
        self, detections: List[Dict[str, Any]]
    ) -> Tuple[List[int], List[int]]:
        """使用IoU进行检测-轨迹匹配"""
        from scipy.optimize import linear_sum_assignment

        if len(detections) == 0 or len(self.tracks) == 0:
            return [], []

        cost_matrix = np.zeros((len(detections), len(self.tracks)))

        for i, det in enumerate(detections):
            for j, (tid, track) in enumerate(self.tracks.items()):
                iou = self._calc_iou(det['bbox'], track.bbox)
                cost_matrix[i][j] = 1.0 - iou

        row_indices, col_indices = linear_sum_assignment(cost_matrix)

        matched_dets = []
        matched_tracks = []
        for r, c in zip(row_indices, col_indices):
            if cost_matrix[r, c] < (1.0 - self.iou_threshold):
                matched_dets.append(r)
                matched_tracks.append(c)

        return matched_dets, matched_tracks

    @staticmethod
    def _calc_iou(box_a: List[float], box_b: List[float]) -> float:
        """计算两个框的IoU"""
        x1 = max(box_a[0], box_b[0])
        y1 = max(box_a[1], box_b[1])
        x2 = min(box_a[2], box_b[2])
        y2 = min(box_a[3], box_b[3])

        inter_area = max(0, x2 - x1) * max(0, y2 - y1)

        area_a = (box_a[2] - box_a[0]) * (box_a[3] - box_a[1])
        area_b = (box_b[2] - box_b[0]) * (box_b[3] - box_b[1])
        union_area = area_a + area_b - inter_area

        return inter_area / union_area if union_area > 0 else 0

    def _find_best_track(self, bbox: List[float]) -> Optional[int]:
        """找到与给定bbox最佳匹配的轨迹"""
        best_tid = None
        best_iou = self.iou_threshold

        for tid, track in self.tracks.items():
            if track.is_confirmed:
                iou = self._calc_iou(bbox, track.bbox)
                if iou > best_iou:
                    best_iou = iou
                    best_tid = tid

        return best_tid

    def get_active_tracks(self) -> List[Dict[str, Any]]:
        """获取所有活跃轨迹"""
        return [
            {
                'track_id': t.track_id,
                'bbox': t.bbox,
                'class_id': t.class_id,
                'class_name': t.class_name,
                'confidence': t.confidence,
                'age': t.age,
                'hits': t.hits,
                'confirmed': t.is_confirmed,
            }
            for t in self.tracks.values()
            if t.is_confirmed or t.hits >= 1
        ]

    def reset(self):
        """重置跟踪器"""
        self.tracks.clear()
        self._next_id = 1
        self.frame_count = 0
