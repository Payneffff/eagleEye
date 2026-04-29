"""
反光衣检测分类器

基于人员检测 + 上身区域裁剪 + 二次分类的方式实现反光衣检测：
1. 先用YOLO检测人员
2. 裁剪人员上身区域
3. 用分类模型判断是否穿着反光衣
"""

import cv2
import numpy as np
from typing import List, Tuple, Optional, Dict, Any
from dataclasses import dataclass


@dataclass
class VestResult:
    """反光衣检测结果"""
    person_bbox: List[int]      # 人员边界框 [x1, y1, x2, y2]
    has_vest: bool              # 是否穿反光衣
    confidence: float           # 置信度
    vest_color: Optional[str] = None  # 反光衣颜色


class VestClassifier:
    """反光衣分类器"""

    VEST_COLORS = {
        0: 'orange',
        1: 'yellow',
        2: 'green',
        3: 'blue',
        4: 'red',
        5: 'other'
    }

    def __init__(self, model_path: str = 'models/vest_classifier.onnx'):
        """
        初始化分类器

        Args:
            model_path: 分类模型路径 (ONNX/TensorRT)
        """
        self.model = None
        self.input_size = (96, 96)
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
                logger = trt.Logger(trt.Logger.WARNING)
                with open(model_path, 'rb') as f:
                    runtime = trt.Runtime(logger)
                    engine = runtime.deserialize_cuda_engine(f.read())
                self.trt_context = engine.create_execution_context()
                self.backend = 'tensorrt'
            except Exception:
                self.backend = 'fallback'

    def extract_upper_body(
        self,
        image: np.ndarray,
        person_bbox: List[int],
        padding_ratio: float = 0.15
    ) -> Optional[Tuple[np.ndarray, List[int]]]:
        """
        提取上身区域

        Args:
            image: 原始图像
            person_bbox: 人员边界框 [x1, y1, x2, y2]
            padding_ratio: 扩展比例

        Returns:
            (上身区域图像, 上身边界框) 或 None
        """
        x1, y1, x2, y2 = person_bbox
        person_height = y2 - y1
        person_width = x2 - x1

        # 上身区域：从头部下方到身体中间偏下
        upper_start_y = int(y1 + person_height * 0.15)
        upper_end_y = int(y1 + person_height * 0.65)
        pad_w = int(person_width * padding_ratio)
        pad_h = int((upper_end_y - upper_start_y) * padding_ratio)

        upper_x1 = max(0, x1 - pad_w)
        upper_x2 = min(image.shape[1], x2 + pad_w)
        upper_y1 = max(0, upper_start_y - pad_h)
        upper_y2 = min(image.shape[0], upper_end_y + pad_h)

        if upper_x2 <= upper_x1 or upper_y2 <= upper_y1:
            return None

        upper_region = image[upper_y1:upper_y2, upper_x1:upper_x2]

        return upper_region, [upper_x1, upper_y1, upper_x2, upper_y2]

    def preprocess(self, upper_image: np.ndarray) -> np.ndarray:
        """预处理上身图像"""
        img = cv2.resize(upper_image, self.input_size)
        img = cv2.cvtColor(img, cv2.COLOR_BGR2RGB)
        img = img.astype(np.float32) / 255.0
        img = np.transpose(img, (2, 0, 1))
        img = np.expand_dims(img, axis=0)
        return img

    def classify(self, upper_image: np.ndarray) -> Tuple[bool, float, int]:
        """
        分类是否穿反光衣

        Args:
            upper_image: 上身区域图像

        Returns:
            (has_vest, confidence, color_class_id)
        """
        if self.backend == 'fallback':
            return self._fallback_classify(upper_image)

        input_data = self.preprocess(upper_image)

        if self.backend == 'onnx':
            input_name = self.model.get_inputs()[0].name
            outputs = self.model.run(None, {input_name: input_data})
            probs = outputs[0][0]
        else:
            probs = np.array([0.5, 0.5])

        has_vest = probs[0] > 0.5
        confidence = float(probs[0] if has_vest else 1 - probs[0])
        color_id = int(np.argmax(probs[1:]))

        return has_vest, confidence, color_id

    def _fallback_classify(self, upper_image: np.ndarray) -> Tuple[bool, float, int]:
        """
        基于亮度/颜色特征的备用分类方法

        反光衣特征：高亮度、橙黄色调、条纹纹理
        """
        hsv = cv2.cvtColor(upper_image, cv2.COLOR_BGR2HSV)

        # 检测高亮橙色/黄色区域（反光衣典型颜色）
        color_ranges = [
            ([10, 80, 150], [30, 255, 255]),   # 橙色
            ([20, 80, 150], [35, 255, 255]),   # 黄色
            ([25, 40, 180], [33, 200, 255]),   # 浅黄
        ]

        total_pixels = upper_image.shape[0] * upper_image.shape[1]
        colored_pixels = 0

        for lower, upper in color_ranges:
            mask = cv2.inRange(hsv, np.array(lower), np.array(upper))
            colored_pixels += cv2.countNonZero(mask)

        # 检测高亮度区域（反光材料特征）
        lab = cv2.cvtColor(upper_image, cv2.COLOR_BGR2LAB)
        l_channel = lab[:, :, 0]
        _, bright_mask = cv2.threshold(l_channel, 180, 255, cv2.THRESH_BINARY)
        bright_pixels = cv2.countNonZero(bright_mask)

        # 综合判断
        color_ratio = colored_pixels / total_pixels
        bright_ratio = bright_pixels / total_pixels

        combined_score = color_ratio * 2 + bright_ratio
        has_vest = combined_score > 0.3
        confidence = min(combined_score * 2, 0.95)

        return has_vest, confidence, 0

    def detect(
        self,
        image: np.ndarray,
        person_detections: List[Dict[str, Any]]
    ) -> List[VestResult]:
        """
        对检测结果中的每个人进行反光衣检测

        Args:
            image: 原始图像
            person_detections: 人员检测结果列表

        Returns:
            反光衣检测结果列表
        """
        results = []

        for det in person_detections:
            bbox = det.get('bbox', [])
            if len(bbox) != 4:
                continue

            result = self.extract_upper_body(image, bbox)
            if result is None:
                continue

            upper_image, upper_bbox = result
            has_vest, confidence, color_id = self.classify(upper_image)

            results.append(VestResult(
                person_bbox=bbox,
                has_vest=has_vest,
                confidence=confidence,
                vest_color=self.VEST_COLORS.get(color_id, 'unknown')
            ))

        return results
