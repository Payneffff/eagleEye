"""
安全帽检测分类器

基于人员检测 + 头部区域裁剪 + 二次分类的方式实现安全帽检测：
1. 先用YOLO检测人员
2. 裁剪人员头部区域
3. 用轻量级分类模型判断是否佩戴安全帽
"""

import cv2
import numpy as np
from typing import List, Tuple, Optional, Dict, Any
from dataclasses import dataclass


@dataclass
class HelmetResult:
    """安全帽检测结果"""
    person_bbox: List[int]  # 人员边界框 [x1, y1, x2, y2]
    has_helmet: bool       # 是否佩戴安全帽
    confidence: float      # 置信度
    helmet_color: Optional[str] = None  # 安全帽颜色(可选)
    head_bbox: Optional[List[int]] = None  # 头部区域


class HelmetClassifier:
    """安全帽分类器"""

    # 颜色映射
    HELMET_COLORS = {
        0: 'red',
        1: 'yellow',
        2: 'blue',
        3: 'white',
        4: 'orange',
        5: 'other'
    }

    def __init__(self, model_path: str = 'models/helmet_classifier.onnx'):
        """
        初始化分类器

        Args:
            model_path: 分类模型路径 (ONNX/TensorRT)
        """
        self.model = None
        self.input_size = (64, 64)
        self._load_model(model_path)

    def _load_model(self, model_path: str):
        """加载分类模型"""
        try:
            import onnxruntime as ort
            session_options = ort.SessionOptions()
            session_options.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL
            self.model = ort.InferenceSession(model_path, session_options)
            self.backend = 'onnx'
        except ImportError:
            pass

        if self.model is None:
            try:
                import tensorrt as trt
                import pycuda.driver as cuda
                logger = trt.Logger(trt.Logger.WARNING)
                with open(model_path, 'rb') as f:
                    runtime = trt.Runtime(logger)
                    engine = runtime.deserialize_cuda_engine(f.read())
                self.trt_context = engine.create_execution_context()
                self.backend = 'tensorrt'
            except Exception:
                self.backend = 'fallback'

    def extract_head_region(
        self,
        image: np.ndarray,
        person_bbox: List[int],
        padding_ratio: float = 0.3
    ) -> Optional[np.ndarray]:
        """
        提取头部区域

        Args:
            image: 原始图像
            person_bbox: 人员边界框 [x1, y1, x2, y2]
            padding_ratio: 扩展比例

        Returns:
            头部区域图像，如果提取失败返回None
        """
        x1, y1, x2, y2 = person_bbox
        person_height = y2 - y1
        person_width = x2 - x1

        # 头部通常在人体上部 0-30% 区域
        head_height = int(person_height * 0.3)
        head_width = int(person_width * 0.5)

        # 头部中心位置
        center_x = (x1 + x2) // 2
        head_y1 = max(0, y1 - int(head_height * padding_ratio))
        head_y2 = min(image.shape[0], y1 + head_height + int(head_height * padding_ratio))
        head_x1 = max(0, center_x - head_width // 2 - int(head_width * padding_ratio))
        head_x2 = min(image.shape[1], center_x + head_width // 2 + int(head_width * padding_ratio))

        if head_x2 <= head_x1 or head_y2 <= head_y1:
            return None

        head_region = image[head_y1:head_y2, head_x1:head_x2]

        return head_region, [head_x1, head_y1, head_x2, head_y2]

    def preprocess(self, head_image: np.ndarray) -> np.ndarray:
        """预处理头部图像"""
        img = cv2.resize(head_image, self.input_size)
        img = cv2.cvtColor(img, cv2.COLOR_BGR2RGB)
        img = img.astype(np.float32) / 255.0
        img = np.transpose(img, (2, 0, 1))
        img = np.expand_dims(img, axis=0)
        return img

    def classify(self, head_image: np.ndarray) -> Tuple[bool, float, int]:
        """
        分类是否佩戴安全帽

        Args:
            head_image: 头部区域图像

        Returns:
            (has_helmet, confidence, color_class_id)
        """
        if self.backend == 'fallback':
            return self._fallback_classify(head_image)

        input_data = self.preprocess(head_image)

        if self.backend == 'onnx':
            input_name = self.model.get_inputs()[0].name
            outputs = self.model.run(None, {input_name: input_data})
            probs = outputs[0][0]
        else:
            probs = np.array([0.5, 0.5])

        has_helmet = probs[0] > 0.5
        confidence = float(probs[0] if has_helmet else 1 - probs[0])
        color_id = int(np.argmax(probs[1:]))

        return has_helmet, confidence, color_id

    def _fallback_classify(self, head_image: np.ndarray) -> Tuple[bool, float, int]:
        """
        基于颜色特征的备用分类方法

        当没有可用模型时，使用简单的颜色特征判断
        """
        hsv = cv2.cvtColor(head_image, cv2.COLOR_BGR2HSV)

        # 检测亮黄色/橙色/红色/蓝色/白色区域（常见安全帽颜色）
        color_ranges = [
            ([15, 100, 100], [35, 255, 255]),   # 黄色
            ([0, 100, 100], [10, 255, 255]),     # 红色
            ([100, 100, 100], [130, 255, 255]),  # 蓝色
            ([170, 50, 50], [180, 255, 255]),    # 粉红/橙红
        ]

        total_pixels = head_image.shape[0] * head_image.shape[1]
        colored_pixels = 0

        for lower, upper in color_ranges:
            mask = cv2.inRange(hsv, np.array(lower), np.array(upper))
            colored_pixels += cv2.countNonZero(mask)

        # 检测白色
        gray = cv2.cvtColor(head_image, cv2.COLOR_BGR2GRAY)
        _, white_mask = cv2.threshold(gray, 200, 255, cv2.THRESH_BINARY)
        white_pixels = cv2.countNonZero(white_mask)
        colored_pixels += white_pixels * 0.5

        ratio = colored_pixels / total_pixels
        has_helmet = ratio > 0.15
        confidence = min(ratio * 3, 0.95)

        return has_helmet, confidence, 0

    def detect(
        self,
        image: np.ndarray,
        person_detections: List[Dict[str, Any]]
    ) -> List[HelmetResult]:
        """
        对检测结果中的每个人进行安全帽检测

        Args:
            image: 原始图像
            person_detections: 人员检测结果列表

        Returns:
            安全帽检测结果列表
        """
        results = []

        for det in person_detections:
            bbox = det.get('bbox', [])
            if len(bbox) != 4:
                continue

            result = self.extract_head_region(image, bbox)
            if result is None:
                continue

            head_image, head_bbox = result
            has_helmet, confidence, color_id = self.classify(head_image)

            results.append(HelmetResult(
                person_bbox=bbox,
                has_helmet=has_helmet,
                confidence=confidence,
                helmet_color=self.HELMET_COLORS.get(color_id, 'unknown'),
                head_bbox=head_bbox
            ))

        return results
