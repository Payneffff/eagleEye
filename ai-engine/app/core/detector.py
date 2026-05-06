"""
目标检测器 - 支持 TensorRT 和 ONNX Runtime 的 YOLO11 实现
"""

import cv2
import numpy as np
from typing import List, Tuple, Dict, Any, Optional
from pathlib import Path

# 尝试导入 TensorRT，如果失败则使用 ONNX Runtime
try:
    import tensorrt as trt
    import pycuda.driver as cuda
    import pycuda.autoinit
    TENSORRT_AVAILABLE = True
except ImportError:
    TENSORRT_AVAILABLE = False
    import onnxruntime as ort


class DetectionResult:
    """检测结果"""
    def __init__(self, bbox: List[float], confidence: float, class_id: int, class_name: str):
        self.bbox = bbox  # [x1, y1, x2, y2]
        self.confidence = confidence
        self.class_id = class_id
        self.class_name = class_name


class BaseDetector:
    """检测器基类"""
    
    # COCO类别映射 (YOLO默认)
    CLASS_NAMES = [
        'person', 'bicycle', 'car', 'motorcycle', 'airplane', 'bus', 'train', 'truck', 'boat',
        'traffic light', 'fire hydrant', 'stop sign', 'parking meter', 'bench', 'bird', 'cat',
        'dog', 'horse', 'sheep', 'cow', 'elephant', 'bear', 'zebra', 'giraffe', 'backpack',
        'umbrella', 'handbag', 'tie', 'suitcase', 'frisbee', 'skis', 'snowboard', 'sports ball',
        'kite', 'baseball bat', 'baseball glove', 'skateboard', 'surfboard', 'tennis racket',
        'bottle', 'wine glass', 'cup', 'fork', 'knife', 'spoon', 'bowl', 'banana', 'apple',
        'sandwich', 'orange', 'broccoli', 'carrot', 'hot dog', 'pizza', 'donut', 'cake', 'chair',
        'couch', 'potted plant', 'bed', 'dining table', 'toilet', 'tv', 'laptop', 'mouse',
        'remote', 'keyboard', 'cell phone', 'microwave', 'oven', 'toaster', 'sink', 'refrigerator',
        'book', 'clock', 'vase', 'scissors', 'teddy bear', 'hair drier', 'toothbrush'
    ]
    
    def __init__(self, model_path: str, input_size: Tuple[int, int] = (640, 640)):
        self.model_path = model_path
        self.input_size = input_size
    
    def preprocess(self, image: np.ndarray) -> np.ndarray:
        """图像预处理"""
        img = cv2.resize(image, self.input_size)
        img = cv2.cvtColor(img, cv2.COLOR_BGR2RGB)
        img = img.astype(np.float32) / 255.0
        img = np.transpose(img, (2, 0, 1))
        img = np.expand_dims(img, axis=0)
        return img
    
    def postprocess(
        self,
        output: np.ndarray,
        orig_shape: Tuple[int, int],
        conf_threshold: float = 0.5,
        iou_threshold: float = 0.45
    ) -> List[DetectionResult]:
        """后处理"""
        detections = []
        
        # 解析YOLO输出
        for det in output[0]:
            conf = det[4]
            if conf < conf_threshold:
                continue
            
            x, y, w, h = det[0:4]
            cls = int(det[5])
            
            x1 = int((x - w/2) * orig_shape[1] / self.input_size[0])
            y1 = int((y - h/2) * orig_shape[0] / self.input_size[1])
            x2 = int((x + w/2) * orig_shape[1] / self.input_size[0])
            y2 = int((y + h/2) * orig_shape[0] / self.input_size[1])
            
            detections.append(DetectionResult(
                bbox=[max(0, x1), max(0, y1), x2, y2],
                confidence=float(conf),
                class_id=cls,
                class_name=self.CLASS_NAMES[cls] if cls < len(self.CLASS_NAMES) else 'unknown'
            ))
        
        return self._nms(detections, iou_threshold)
    
    def _nms(self, detections: List[DetectionResult], iou_threshold: float) -> List[DetectionResult]:
        """非极大值抑制"""
        if not detections:
            return []
        
        boxes = np.array([d.bbox for d in detections])
        scores = np.array([d.confidence for d in detections])
        
        x1 = boxes[:, 0]
        y1 = boxes[:, 1]
        x2 = boxes[:, 2]
        y2 = boxes[:, 3]
        
        areas = (x2 - x1) * (y2 - y1)
        order = scores.argsort()[::-1]
        
        keep = []
        while order.size > 0:
            i = order[0]
            keep.append(i)
            
            xx1 = np.maximum(x1[i], x1[order[1:]])
            yy1 = np.maximum(y1[i], y1[order[1:]])
            xx2 = np.minimum(x2[i], x2[order[1:]])
            yy2 = np.minimum(y2[i], y2[order[1:]])
            
            w = np.maximum(0, xx2 - xx1)
            h = np.maximum(0, yy2 - yy1)
            inter = w * h
            
            iou = inter / (areas[i] + areas[order[1:]] - inter)
            inds = np.where(iou <= iou_threshold)[0]
            order = order[inds + 1]
        
        return [detections[i] for i in keep]
    
    def detect(
        self,
        image: np.ndarray,
        conf_threshold: float = 0.5,
        iou_threshold: float = 0.45
    ) -> List[DetectionResult]:
        """执行目标检测"""
        raise NotImplementedError


class TensorRTDetector(BaseDetector):
    """TensorRT目标检测器"""
    
    def __init__(self, engine_path: str, input_size: Tuple[int, int] = (640, 640)):
        super().__init__(engine_path, input_size)
        if not TENSORRT_AVAILABLE:
            raise ImportError("TensorRT not available")
        
        self.logger = trt.Logger(trt.Logger.WARNING)
        self._load_engine(engine_path)
        self._allocate_buffers()
    
    def _load_engine(self, engine_path: str):
        """加载TensorRT引擎"""
        engine_path = Path(engine_path)
        if not engine_path.exists():
            raise FileNotFoundError(f"Engine file not found: {engine_path}")
        
        with open(engine_path, 'rb') as f:
            runtime = trt.Runtime(self.logger)
            self.engine = runtime.deserialize_cuda_engine(f.read())
        
        self.context = self.engine.create_execution_context()
    
    def _allocate_buffers(self):
        """分配输入输出缓冲区"""
        self.inputs = []
        self.outputs = []
        self.bindings = []
        
        for i in range(self.engine.num_io_tensors):
            name = self.engine.get_tensor_name(i)
            shape = self.engine.get_tensor_shape(name)
            dtype = trt.nptype(self.engine.get_tensor_dtype(name))
            
            if shape[0] == -1:
                shape = (1,) + shape[1:]
            
            size = trt.volume(shape)
            host_mem = cuda.pagelocked_empty(size, dtype)
            device_mem = cuda.mem_alloc(host_mem.nbytes)
            
            self.bindings.append(int(device_mem))
            
            if self.engine.get_tensor_mode(name) == trt.TensorIOMode.INPUT:
                self.inputs.append({
                    'name': name,
                    'host': host_mem,
                    'device': device_mem,
                    'shape': shape
                })
            else:
                self.outputs.append({
                    'name': name,
                    'host': host_mem,
                    'device': device_mem,
                    'shape': shape
                })
        
        self.stream = cuda.Stream()
    
    def infer(self, image: np.ndarray) -> np.ndarray:
        """执行推理"""
        input_data = self.preprocess(image)
        
        self.context.set_input_shape(self.inputs[0]['name'], input_data.shape)
        
        np.copyto(self.inputs[0]['host'], input_data.ravel())
        cuda.memcpy_htod_async(self.inputs[0]['device'], self.inputs[0]['host'], self.stream)
        
        self.context.execute_async_v3(stream_handle=self.stream.handle)
        
        for out in self.outputs:
            cuda.memcpy_dtoh_async(out['host'], out['device'], self.stream)
        
        self.stream.synchronize()
        
        output = self.outputs[0]['host'].reshape(
            self.context.get_tensor_shape(self.outputs[0]['name'])
        )
        
        return output
    
    def detect(
        self,
        image: np.ndarray,
        conf_threshold: float = 0.5,
        iou_threshold: float = 0.45
    ) -> List[DetectionResult]:
        """执行目标检测"""
        orig_shape = image.shape[:2]
        output = self.infer(image)
        return self.postprocess(output, orig_shape, conf_threshold, iou_threshold)
    
    def __del__(self):
        """清理资源"""
        if hasattr(self, 'stream'):
            self.stream.synchronize()


class ONNXDetector(BaseDetector):
    """ONNX Runtime目标检测器（备选）"""
    
    def __init__(self, model_path: str, input_size: Tuple[int, int] = (640, 640)):
        super().__init__(model_path, input_size)
        
        # 创建 ONNX Runtime 会话
        providers = ['CPUExecutionProvider']
        self.session = ort.InferenceSession(model_path, providers=providers)
        
        # 获取输入输出信息
        self.input_name = self.session.get_inputs()[0].name
        self.output_name = self.session.get_outputs()[0].name
    
    def infer(self, image: np.ndarray) -> np.ndarray:
        """执行推理"""
        input_data = self.preprocess(image)
        outputs = self.session.run([self.output_name], {self.input_name: input_data})
        return outputs[0]
    
    def detect(
        self,
        image: np.ndarray,
        conf_threshold: float = 0.5,
        iou_threshold: float = 0.45
    ) -> List[DetectionResult]:
        """执行目标检测"""
        orig_shape = image.shape[:2]
        output = self.infer(image)
        return self.postprocess(output, orig_shape, conf_threshold, iou_threshold)


# 导出兼容的检测器类名
if TENSORRT_AVAILABLE:
    Detector = TensorRTDetector
else:
    Detector = ONNXDetector
