"""
通用图像分类器

支持安全帽颜色、反光衣颜色、车辆类型等分类任务
基于ONNX Runtime或TensorRT的轻量级分类模型
"""

import cv2
import numpy as np
from typing import List, Tuple, Optional, Dict, Any
from dataclasses import dataclass
from enum import Enum


class HelmetColor(Enum):
    """安全帽颜色"""
    RED = "red"
    YELLOW = "yellow"
    BLUE = "blue"
    WHITE = "white"
    ORANGE = "orange"
    NONE = "none"


class VestColor(Enum):
    """反光衣颜色"""
    ORANGE = "orange"
    YELLOW = "yellow"
    GREEN = "green"
    BLUE = "blue"
    RED = "red"
    NONE = "none"


@dataclass
class ClassificationResult:
    """分类结果"""
    label: str
    confidence: float
    class_id: int
    probabilities: Optional[Dict[str, float]] = None


class ImageClassifier:
    """
    通用图像分类器

    支持多种分类任务：
    - 安全帽颜色分类 (6类)
    - 反光衣颜色分类 (5类)
    - 车辆类型分类 (轿车/卡车/巴士/摩托车/自行车)
    """

    def __init__(self, model_path: str, input_size: Tuple[int, int] = (64, 64), num_classes: int = 6):
        self.input_size = input_size
        self.num_classes = num_classes
        self.model = self._load_model(model_path)
        self.class_names: List[str] = []

    def _load_model(self, path: str):
        """加载分类模型"""
        try:
            import onnxruntime as ort
            session_options = ort.SessionOptions()
            session_options.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL
            return ort.InferenceSession(path, session_options)
        except ImportError:
            pass

        try:
            import tensorrt as trt
            import pycuda.driver as cuda
            logger = trt.Logger(trt.Logger.WARNING)
            with open(path, 'rb') as f:
                runtime = trt.Runtime(logger)
                engine = runtime.deserialize_cuda_engine(f.read())
            ctx = engine.create_execution_context()
            return {'type': 'tensorrt', 'ctx': ctx}
        except Exception:
            pass

        return None

    def preprocess(self, image: np.ndarray) -> np.ndarray:
        """预处理图像"""
        img = cv2.resize(image, self.input_size)
        img = cv2.cvtColor(img, cv2.COLOR_BGR2RGB)
        img = img.astype(np.float32) / 255.0
        img = np.transpose(img, (2, 0, 1))
        return np.expand_dims(img, axis=0)

    def classify(self, image: np.ndarray) -> ClassificationResult:
        """
        执行分类

        Args:
            image: BGR格式的numpy数组

        Returns:
            分类结果
        """
        if self.model is None:
            return self._fallback_classify(image)

        input_data = self.preprocess(image)

        if isinstance(self.model, dict) and self.model.get('type') == 'tensorrt':
            # TensorRT推理
            import numpy as np
            output = np.zeros((1, self.num_classes), dtype=np.float32)
            self.model['ctx'].execute_v2(
                bindings=[int(input_data.ctypes.data), int(output.ctypes.data)],
                inputs=[input_data],
                outputs=[output],
            )
            probs = output[0]
        else:
            # ONNX推理
            input_name = self.model.get_inputs()[0].name
            outputs = self.model.run(None, {input_name: input_data})
            probs = outputs[0][0]

        class_id = int(np.argmax(probs))
        confidence = float(probs[class_id])
        label = self.class_names[class_id] if class_id < len(self.class_names) else str(class_id)

        prob_dict = {}
        for i, name in enumerate(self.class_names):
            prob_dict[name] = round(float(probs[i]), 4)

        return ClassificationResult(
            label=label,
            confidence=confidence,
            class_id=class_id,
            probabilities=prob_dict,
        )

    def _fallback_classify(self, image: np.ndarray) -> ClassificationResult:
        """无模型时的备用分类（基于颜色特征）"""
        hsv = cv2.cvtColor(image, cv2.COLOR_BGR2HSV)
        gray = cv2.cvtColor(image, cv2.COLOR_BGR2GRAY)

        # 检测各颜色区域占比
        colors = {
            'red': [([0, 100, 100], [10, 255, 255])],
            'yellow': ([15, 80, 150], [35, 255, 255]),
            'blue': ([100, 100, 100], [130, 255, 255]),
            'white': [(200, 200), (255, 255)],
            'orange': ([10, 80, 150], [25, 255, 255]),
        }

        total_pixels = image.shape[0] * image.shape[1]
        scores = {}

        for name, ranges in colors.items():
            count = 0
            for lower, upper in ranges:
                if name == 'white':
                    _, mask = cv2.threshold(gray, lower[0], 255, cv2.THRESH_BINARY)
                    count += cv2.countNonZero(mask)
                else:
                    mask = cv2.inRange(hsv, np.array(lower), np.array(upper))
                    count += cv2.countNonZero(mask)
            scores[name] = count / total_pixels

        best_color = max(scores, key=scores.get)
        return ClassificationResult(
            label=best_color,
            confidence=min(scores[best_color] * 3, 0.95),
            class_id=0,
            probabilities={k: round(v, 4) for k, v in scores.items()},
        )


def create_helmet_classifier(model_path: str = "models/helmet_classifier.onnx") -> ImageClassifier:
    """创建安全帽颜色分类器"""
    classifier = ImageClassifier(
        model_path=model_path,
        input_size=(64, 64),
        num_classes=6,
    )
    classifier.class_names = ["red", "yellow", "blue", "white", "orange", "no_helmet"]
    return classifier


def create_vest_classifier(model_path: str = "models/vest_classifier.onnx") -> ImageClassifier:
    """创建反光衣颜色分类器"""
    classifier = ImageClassifier(
        model_path=model_path,
        input_size=(96, 96),
        num_classes=5,
    )
    classifier.class_names = ["orange", "yellow", "green", "blue", "red"]
    return classifier
