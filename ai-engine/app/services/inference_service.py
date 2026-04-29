"""
推理服务 - 统一推理编排层

负责协调检测器、分类器、跟踪器等组件，提供完整的推理流水线：
1. 图像解码与预处理
2. 目标检测 (YOLO11 + TensorRT)
3. 目标分类 (安全帽/反光衣)
4. 目标跟踪 (跨帧关联)
5. 后处理 (NMS、ROI过滤、结果格式化)
"""

import time
import numpy as np
from typing import List, Dict, Any, Optional, Tuple
from dataclasses import dataclass

from app.core.detector import TensorRTDetector, DetectionResult as DetResult
from app.core.helmet_classifier import HelmetClassifier, HelmetResult
from app.core.vest_classifier import VestClassifier, VestResult
from app.core.tracker import MultiObjectTracker, Track
from app.core.preprocessor import letterbox_resize, normalize_image, to_tensor
from app.utils.nms import nms_by_class


@dataclass
class InferenceConfig:
    """推理配置"""
    conf_threshold: float = 0.5
    iou_threshold: float = 0.45
    enable_tracking: bool = False
    enable_helmet: bool = True
    enable_vest: bool = True
    max_detections: int = 300


@dataclass
class InferenceOutput:
    """推理输出"""
    detections: List[Dict[str, Any]]
    tracks: Optional[List[Dict[str, Any]]] = None
    helmet_results: Optional[List[Dict[str, Any]]] = None
    vest_results: Optional[List[Dict[str, Any]]] = None
    inference_time_ms: float = 0
    preprocess_ms: float = 0
    detect_ms: float = 0
    classify_ms: float = 0
    track_ms: float = 0


class InferenceService:
    """
    推理服务

    提供统一的推理接口，自动编排检测→分类→跟踪的完整流水线。
    支持同步和异步调用模式。
    """

    def __init__(self, config: Optional[InferenceConfig] = None):
        self.config = config or InferenceConfig()
        self.detector: Optional[TensorRTDetector] = None
        self.helmet_classifier: Optional[HelmetClassifier] = None
        self.vest_classifier: Optional[VestClassifier] = None
        self.tracker: Optional[MultiObjectTracker] = None
        self._ready = False

    def set_detector(self, detector: TensorRTDetector):
        """设置检测器"""
        self.detector = detector
        self._check_ready()

    def set_helmet_classifier(self, classifier: HelmetClassifier):
        """设置安全帽分类器"""
        self.helmet_classifier = classifier
        self._check_ready()

    def set_vest_classifier(self, classifier: VestClassifier):
        """设置反光衣分类器"""
        self.vest_classifier = classifier
        self._check_ready()

    def set_tracker(self, tracker: MultiObjectTracker):
        """设置跟踪器"""
        self.tracker = tracker

    def _check_ready(self):
        """检查是否就绪"""
        self._ready = self.detector is not None

    def is_ready(self) -> bool:
        """检查服务是否就绪"""
        return self._ready

    @property
    def gpu_available(self) -> bool:
        """GPU是否可用"""
        try:
            import torch
            return torch.cuda.is_available()
        except ImportError:
            return False

    async def load_models(self):
        """加载所有模型（由lifespan调用）"""
        pass

    async def cleanup(self):
        """清理资源"""
        if self.tracker:
            self.tracker.reset()

    def detect(
        self,
        image: np.ndarray,
        detect_types: Optional[List[str]] = None,
        confidence_threshold: Optional[float] = None,
        iou_threshold: Optional[float] = None,
    ) -> InferenceOutput:
        """
        执行完整推理流水线

        Args:
            image: 输入图像 (BGR, HWC)
            detect_types: 指定检测类型过滤
            confidence_threshold: 置信度阈值
            iou_threshold: IoU阈值

        Returns:
            InferenceOutput 完整推理结果
        """
        total_start = time.time()
        conf_thresh = confidence_threshold or self.config.conf_threshold
        iou_thresh = iou_threshold or self.config.iou_threshold

        output = InferenceOutput(detections=[], inference_time_ms=0)

        if self.detector is None:
            return output

        preprocess_start = time.time()
        orig_shape = image.shape[:2]

        detect_start = time.time()
        raw_detections = self.detector.detect(image, conf_thresh, iou_thresh)
        output.detect_ms = (time.time() - detect_start) * 1000
        output.preprocess_ms = (detect_start - preprocess_start) * 1000

        output.detections = [
            {
                'bbox': d.bbox,
                'confidence': round(d.confidence, 4),
                'class_id': d.class_id,
                'class_name': d.class_name,
            }
            for d in raw_detections
        ]

        classify_start = time.time()

        persons = [d for d in raw_detections if d.class_name == 'person']

        if self.config.enable_helmet and self.helmet_classifier and persons:
            person_dicts = [{'bbox': d.bbox} for d in persons]
            helmet_results = self.helmet_classifier.detect(image, person_dicts)
            output.helmet_results = [
                {
                    'person_bbox': h.person_bbox,
                    'has_helmet': h.has_helmet,
                    'confidence': round(h.confidence, 4),
                    'helmet_color': h.helmet_color,
                    'head_bbox': h.head_bbox,
                }
                for h in helmet_results
            ]

        if self.config.enable_vest and self.vest_classifier and persons:
            person_dicts = [{'bbox': d.bbox} for d in persons]
            vest_results = self.vest_classifier.detect(image, person_dicts)
            output.vest_results = [
                {
                    'person_bbox': v.person_bbox,
                    'has_vest': v.has_vest,
                    'confidence': round(v.confidence, 4),
                    'vest_color': v.vest_color,
                }
                for v in vest_results
            ]

        output.classify_ms = (time.time() - classify_start) * 1000

        track_start = time.time()
        if self.config.enable_tracking and self.tracker and raw_detections:
            tracks = self.tracker.update(raw_detections)
            output.tracks = [
                {
                    'track_id': t.id,
                    'bbox': t.bbox,
                    'class_name': t.cls,
                    'age': t.age,
                    'hits': t.hits,
                    'confidence': getattr(t, 'confidence', 0),
                }
                for t in tracks
            ]
        output.track_ms = (time.time() - track_start) * 1000

        output.inference_time_ms = round((time.time() - total_start) * 1000, 2)

        return output

    def list_detectors(self) -> List[Dict[str, Any]]:
        """列出检测器信息"""
        if self.detector is None:
            return []
        return [{
            'name': 'yolo11x',
            'type': 'object_detection',
            'classes': TensorRTDetector.CLASS_NAMES,
            'loaded': True,
        }]

    def list_classifiers(self) -> List[Dict[str, Any]]:
        """列出行分类器信息"""
        classifiers = []
        if self.helmet_classifier:
            classifiers.append({
                'name': 'helmet_classifier',
                'type': 'helmet_detection',
                'loaded': True,
            })
        if self.vest_classifier:
            classifiers.append({
                'name': 'vest_classifier',
                'type': 'vest_detection',
                'loaded': True,
            })
        return classifiers

    def get_metrics(self) -> Dict[str, Any]:
        """获取性能指标"""
        return {
            'ready': self._ready,
            'detector_loaded': self.detector is not None,
            'helmet_loaded': self.helmet_classifier is not None,
            'vest_loaded': self.vest_classifier is not None,
            'tracking_enabled': self.config.enable_tracking,
            'tracker_active': self.tracker is not None,
            'gpu_available': self.gpu_available,
        }
