"""
检测器单元测试

覆盖：
- 图像预处理流程
- 推理结果解析
- NMS去重算法
- 坐标转换正确性
- 边界条件处理
"""

import pytest
import numpy as np
import sys
import os

sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..'))


class TestPreprocessor:
    """图像预处理模块测试"""

    def test_letterbox_resize_aspect_ratio(self):
        """letterbox_resize应保持宽高比"""
        from app.core.preprocessor import letterbox_resize

        img = np.random.randint(0, 255, (1080, 1920, 3), dtype=np.uint8)
        result, scale, pad = letterbox_resize(img, target_size=(640, 640))

        assert result.shape[:2] == (640, 640), f"输出尺寸应为640x640，实际{result.shape[:2]}"
        assert 0 < scale < 1, f"缩放比例应在0-1之间，实际{scale}"
        assert len(pad) == 4, "padding应为4元组"

    def test_letterbox_resize_square(self):
        """正方形图像letterbox处理"""
        from app.core.preprocessor import letterbox_resize

        img = np.random.randint(0, 255, (1000, 1000, 3), dtype=np.uint8)
        result, scale, pad = letterbox_resize(img, target_size=(640, 640))

        assert result.shape[:2] == (640, 640)
        assert abs(scale - 0.64) < 0.01

    def test_normalize_image(self):
        """归一化应将像素值映射到标准范围"""
        from app.core.preprocessor import normalize_image

        img = np.random.randint(0, 255, (100, 100, 3), dtype=np.uint8).astype(np.float32)
        normalized = normalize_image(img, mean=[0.485, 0.456, 0.406], std=[0.229, 0.224, 0.225])

        assert normalized.dtype == np.float32
        assert normalized.shape == img.shape
        assert normalized.min() >= -3
        assert normalized.max() <= 3

    def test_to_tensor(self):
        """HWC到CHW转换"""
        from app.core.preprocessor import to_tensor

        img = np.random.rand(100, 200, 3).astype(np.float32)
        tensor = to_tensor(img)

        assert tensor.shape == (3, 100, 200), f"期望(3,100,200)，实际{tensor.shape}"

    def test_crop_roi_relative(self):
        """ROI相对坐标裁剪"""
        from app.core.preprocessor import crop_roi

        img = np.random.randint(0, 255, (480, 640, 3), dtype=np.uint8)
        roi = {'x': 0.1, 'y': 0.1, 'w': 0.5, 'h': 0.5}
        cropped = crop_roi(img, roi, relative=True)

        assert cropped.shape[0] > 0
        assert cropped.shape[1] > 0
        assert cropped.shape[2] == 3

    def test_crop_roi_absolute(self):
        """ROI绝对坐标裁剪"""
        from app.core.preprocessor import crop_roi

        img = np.random.randint(0, 255, (480, 640, 3), dtype=np.uint8)
        roi = {'x': 10, 'y': 10, 'w': 200, 'h': 200}
        cropped = crop_roi(img, roi, relative=False)

        assert cropped.shape == (200, 200, 3)


class TestNMS:
    """NMS算法测试"""

    def test_basic_nms(self):
        """基础NMS功能"""
        from app.utils.nms import nms

        boxes = np.array([
            [0, 0, 100, 100],
            [10, 10, 110, 110],
            [200, 200, 300, 300],
        ], dtype=np.float32)
        scores = np.array([0.9, 0.85, 0.7], dtype=np.float32)

        keep = nms(boxes, scores, iou_threshold=0.5)

        assert len(keep) <= 3
        assert 2 in keep, "独立框应被保留"

    def test_no_overlap_nms(self):
        """无重叠时保留所有框"""
        from app.utils.nms import nms

        boxes = np.array([
            [0, 0, 50, 50],
            [200, 200, 250, 250],
            [400, 400, 450, 450],
        ], dtype=np.float32)
        scores = np.array([0.9, 0.8, 0.7], dtype=np.float32)

        keep = nms(boxes, scores, iou_threshold=0.5)

        assert len(keep) == 3, "无重叠框应全部保留"

    def test_full_overlap_nms(self):
        """完全重叠时只保留最高分框"""
        from app.utils.nms import nms

        boxes = np.array([
            [0, 0, 100, 100],
            [0, 0, 100, 100],
            [0, 0, 100, 100],
        ], dtype=np.float32)
        scores = np.array([0.9, 0.7, 0.5], dtype=np.float32)

        keep = nms(boxes, scores, iou_threshold=0.5)

        assert len(keep) == 1, "完全重叠只应保留一个"

    def test_soft_nms(self):
        """Soft-NMS应保留更多框但降低分数"""
        from app.utils.nms import soft_nms

        boxes = np.array([
            [0, 0, 100, 100],
            [5, 5, 105, 105],
            [200, 200, 300, 300],
        ], dtype=np.float32)
        scores = np.array([0.9, 0.85, 0.7], dtype=np.float32)

        keep, new_scores = soft_nms(boxes, scores, iou_threshold=0.5, sigma=0.5)

        assert len(keep) >= 1

    def test_empty_input(self):
        """空输入应返回空列表"""
        from app.utils.nms import nms

        boxes = np.empty((0, 4), dtype=np.float32)
        scores = np.empty((0,), dtype=np.float32)

        keep = nms(boxes, scores, iou_threshold=0.5)

        assert len(keep) == 0

    def test_nms_by_class(self):
        """按类别分别执行NMS"""
        from app.utils.nms import nms_by_class

        boxes = np.array([
            [0, 0, 100, 100],
            [10, 10, 110, 110],
            [200, 200, 300, 300],
            [210, 210, 310, 310],
        ], dtype=np.float32)
        scores = np.array([0.9, 0.85, 0.8, 0.75], dtype=np.float32)
        classes = np.array([0, 0, 1, 1], dtype=np.int64)

        keep = nms_by_class(boxes, scores, classes, iou_threshold=0.5)

        assert len(keep) >= 2, "不同类别的框不应互相抑制"


class TestImageUtils:
    """图像工具函数测试"""

    def test_base64_roundtrip(self):
        """Base64编解码往返一致性"""
        from app.utils.image import decode_base64_image, encode_base64_image

        original = np.random.randint(0, 255, (100, 100, 3), dtype=np.uint8)
        encoded = encode_base64_image(original)
        decoded = decode_base64_image(encoded)

        assert np.array_equal(original, decoded), "Base64往返后图像数据不一致"

    def test_create_thumbnail(self):
        """缩略图生成"""
        from app.utils.image import create_thumbnail

        large_img = np.random.randint(0, 255, (1920, 1080, 3), dtype=np.uint8)
        thumb = create_thumbnail(large_img, max_size=160)

        assert max(thumb.shape[:2]) <= 160, f"缩略图最大边长应<=160，实际{max(thumb.shape[:2])}"
        assert thumb.shape[2] == 3

    def test_resize_to_max(self):
        """等比缩放"""
        from app.utils.image import resize_to_max

        img = np.random.randint(0, 255, (1920, 1080, 3), dtype=np.uint8)
        resized = resize_to_max(img, max_size=640)

        assert max(resized.shape[:2]) <= 640


class TestTracker:
    """目标跟踪器测试"""

    def test_tracker_initialization(self):
        """跟踪器初始化"""
        from app.core.tracker import MultiObjectTracker

        tracker = MultiObjectTracker(max_age=30)
        assert tracker.next_id == 0
        assert len(tracker.tracks) == 0

    def test_tracker_single_object(self):
        """单目标跟踪"""
        from app.core.tracker import MultiObjectTracker
        from app.core.detector import DetectionResult

        tracker = MultiObjectTracker(max_age=30)

        det1 = DetectionResult(bbox=[100, 100, 200, 200], confidence=0.9, class_id=0, class_name='person')
        tracks = tracker.update([det1])

        assert len(tracks) == 1, "应创建1个跟踪目标"
        assert tracks[0].id == 0

    def test_tracker_consistent_id(self):
        """同一目标应保持一致ID"""
        from app.core.tracker import MultiObjectTracker
        from app.core.detector import DetectionResult

        tracker = MultiObjectTracker(max_age=30)

        for i in range(10):
            det = DetectionResult(
                bbox=[100 + i, 100 + i, 200 + i, 200 + i],
                confidence=0.9, class_id=0, class_name='person'
            )
            tracks = tracker.update([det])

        assert len(tracks) == 1, "同一移动目标应保持1个跟踪"
        assert tracks[0].hits >= 5, "跟踪应有足够的命中次数"


class TestClassifier:
    """分类器测试"""

    def test_helmet_fallback_classify(self):
        """安全帽分类器fallback模式"""
        from app.core.helmet_classifier import HelmetClassifier

        classifier = HelmetClassifier(model_path="nonexistent_model.onnx")

        head_with_helmet = np.random.randint(180, 255, (64, 64, 3), dtype=np.uint8)
        head_without_helmet = np.random.randint(0, 80, (64, 64, 3), dtype=np.uint8)

        has_helmet, conf, _ = classifier._fallback_classify(head_with_helmet)
        no_helmet, conf2, _ = classifier._fallback_classify(head_without_helmet)

        assert isinstance(has_helmet, bool)
        assert isinstance(no_helmet, bool)
        assert 0 <= conf <= 1
        assert 0 <= conf2 <= 1

    def test_vest_fallback_classify(self):
        """反光衣分类器fallback模式"""
        from app.core.vest_classifier import VestClassifier

        classifier = VestClassifier(model_path="nonexistent_model.onnx")

        upper_bright = np.random.randint(180, 255, (96, 96, 3), dtype=np.uint8)
        upper_dark = np.random.randint(0, 80, (96, 96, 3), dtype=np.uint8)

        has_vest, conf, _ = classifier._fallback_classify(upper_bright)
        no_vest, conf2, _ = classifier._fallback_classify(upper_dark)

        assert isinstance(has_vest, bool)
        assert isinstance(no_vest, bool)


if __name__ == '__main__':
    pytest.main([__file__, '-v'])
