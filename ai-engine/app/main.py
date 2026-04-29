"""
EagleEye AI Engine - FastAPI主应用

完整的AI推理服务，包含：
- 目标检测 (YOLO11 + TensorRT)
- 安全帽检测
- 反光衣检测
- 告警生成
"""

import os
import time
import base64
import io
from contextlib import asynccontextmanager
from typing import Optional, List, Dict, Any

import cv2
import numpy as np
from PIL import Image
from fastapi import FastAPI, HTTPException, BackgroundTasks, Query
from fastapi.middleware.cors import CORSMiddleware

from app.models.detection import (
    DetectionRequest,
    DetectionResult,
    BatchDetectionRequest,
    BatchDetectionResult,
    Detection,
    BoundingBox,
)
from app.core.detector import TensorRTDetector, DetectionResult as DetResult
from app.core.helmet_classifier import HelmetClassifier, HelmetResult
from app.core.vest_classifier import VestClassifier, VestResult
from app.core.alert_generator import AlertGenerator, AlertRecord


# 全局实例
detector: Optional[TensorRTDetector] = None
helmet_classifier: Optional[HelmetClassifier] = None
vest_classifier: Optional[VestClassifier] = None
alert_generator: Optional[AlertGenerator] = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    """应用生命周期管理"""
    global detector, helmet_classifier, vest_classifier, alert_generator

    print("正在加载AI模型...")
    engine_path = os.getenv("ENGINE_PATH", "models/yolo11x.engine")

    try:
        detector = TensorRTDetector(engine_path)
        print(f"检测模型加载完成: {engine_path}")
    except Exception as e:
        print(f"检测模型加载失败(使用模拟模式): {e}")

    try:
        helmet_classifier = HelmetClassifier(
            os.getenv("HELMET_MODEL_PATH", "models/helmet_classifier.onnx")
        )
        print("安全帽分类器初始化完成")
    except Exception as e:
        print(f"安全帽分类器初始化失败: {e}")

    try:
        vest_classifier = VestClassifier(
            os.getenv("VEST_MODEL_PATH", "models/vest_classifier.onnx")
        )
        print("反光衣分类器初始化完成")
    except Exception as e:
        print(f"反光衣分类器初始化失败: {e}")

    alert_generator = AlertGenerator()
    print("告警生成器初始化完成")

    yield

    print("正在释放资源...")
    detector = None
    helmet_classifier = None
    vest_classifier = None
    alert_generator = None


app = FastAPI(
    title="EagleEye AI Engine",
    description="安防监控AI推理服务 - 支持目标检测、安全帽/反光衣识别、告警自动生成",
    version="1.0.0",
    lifespan=lifespan
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


def decode_image(image_data: str) -> np.ndarray:
    """解码图像 (Base64或URL)"""
    if image_data.startswith('http'):
        import requests
        response = requests.get(image_data, timeout=10)
        image = Image.open(io.BytesIO(response.content))
        return cv2.cvtColor(np.array(image), cv2.COLOR_RGB2BGR)

    image_bytes = base64.b64decode(image_data)
    image = Image.open(io.BytesIO(image_bytes))
    return cv2.cvtColor(np.array(image), cv2.COLOR_RGB2BGR)


def encode_image_to_base64(image: np.ndarray) -> str:
    """将图像编码为Base64"""
    _, buffer = cv2.imencode('.jpg', image, [cv2.IMWRITE_JPEG_QUALITY, 85])
    return base64.b64encode(buffer).decode('utf-8')


@app.get("/health")
async def health_check():
    """健康检查"""
    return {
        "status": "healthy",
        "model_loaded": detector is not None,
        "helmet_ready": helmet_classifier is not None,
        "vest_ready": vest_classifier is not None,
        "version": "1.0.0"
    }


# ==================== 目标检测接口 ====================

@app.post("/detect", response_model=DetectionResult)
async def detect(request: DetectionRequest):
    """执行目标检测"""
    if detector is None:
        raise HTTPException(status_code=503, detail="检测模型未加载")

    try:
        start_time = time.time()
        image = decode_image(request.image)

        results = detector.detect(
            image,
            conf_threshold=request.confidence_threshold,
            iou_threshold=request.iou_threshold
        )

        if request.detect_types:
            results = [r for r in results if r.class_name in request.detect_types]

        inference_time = (time.time() - start_time) * 1000

        detections = [
            Detection(
                bbox=BoundingBox(x1=r.bbox[0], y1=r.bbox[1], x2=r.bbox[2], y2=r.bbox[3]),
                confidence=r.confidence,
                class_id=r.class_id,
                class_name=r.class_name
            ) for r in results
        ]

        return DetectionResult(detections=detections, count=len(detections), inference_time_ms=inference_time)

    except Exception as e:
        raise HTTPException(status_code=500, detail=f"检测失败: {str(e)}")


@app.post("/detect/batch", response_model=BatchDetectionResult)
async def detect_batch(request: BatchDetectionRequest):
    """批量目标检测"""
    if detector is None:
        raise HTTPException(status_code=503, detail="检测模型未加载")

    try:
        start_time = time.time()
        results = []

        for image_data in request.images:
            image = decode_image(image_data)
            det_results = detector.detect(image, request.confidence_threshold, request.iou_threshold)

            detections = [
                Detection(
                    bbox=BoundingBox(x1=r.bbox[0], y1=r.bbox[1], x2=r.bbox[2], y2=r.bbox[3]),
                    confidence=r.confidence, class_id=r.class_id, class_name=r.class_name
                ) for r in det_results
            ]
            results.append(DetectionResult(detections=detections, count=len(detections), inference_time_ms=0))

        return BatchDetectionResult(results=results, total_time_ms=(time.time() - start_time) * 1000)

    except Exception as e:
        raise HTTPException(status_code=500, detail=f"批量检测失败: {str(e)}")


# ==================== 安全帽检测接口 ====================

class HelmetDetectResponse(BaseModel if 'BaseModel' in dir() else object):
    """安全帽检测结果响应（内联定义避免循环导入）"""
    from pydantic import BaseModel
    person_count: int
    helmet_results: List[Dict[str, Any]]
    missing_helmet_count: int
    inference_time_ms: float


@app.post("/detect/helmet")
async def detect_helmet(
    image: str = Query(..., description="Base64编码的图像"),
    confidence_threshold: float = Query(0.6, ge=0, le=1),
    channel_id: int = Query(0, description="通道ID"),
    auto_alert: bool = Query(False, description="是否自动生成告警")
):
    """
    安全帽检测

    检测画面中所有人员是否佩戴安全帽，返回详细结果
    """
    if detector is None or helmet_classifier is None:
        raise HTTPException(status_code=503, detail="模型未就绪")

    try:
        start_time = time.time()
        image_arr = decode_image(image)

        # 先进行人员检测
        person_dets = detector.detect(image_arr, conf_threshold=0.4, iou_threshold=0.45)
        persons = [
            {'bbox': r.bbox, 'confidence': r.confidence}
            for r in person_dets if r.class_name == 'person'
        ]

        # 对每个人员进行安全帽检测
        helmet_results = helmet_classifier.detect(image_arr, persons)
        missing_helmet = [h for h in helmet_results if not h.has_helmet]

        # 转换为响应格式
        result_list = []
        for h in helmet_results:
            result_list.append({
                'person_bbox': h.person_bbox,
                'has_helmet': h.has_helmet,
                'confidence': round(h.confidence, 4),
                'helmet_color': h.helmet_color,
                'head_bbox': h.head_bbox
            })

        inference_time = (time.time() - start_time) * 1000

        response_data = {
            'person_count': len(persons),
            'helmet_results': result_list,
            'missing_helmet_count': len(missing_helmet),
            'inference_time_ms': round(inference_time, 2)
        }

        # 自动生成告警
        if auto_alert and alert_generator and missing_helmet:
            for miss in missing_helmet:
                alert = alert_generator.generate(
                    {'class_name': 'helmet_no', 'confidence': miss.confidence, 'bbox': miss.person_bbox},
                    channel_id=channel_id
                )
                if alert:
                    response_data.setdefault('alerts', []).append(alert.__dict__)

        return response_data

    except Exception as e:
        raise HTTPException(status_code=500, detail=f"安全帽检测失败: {str(e)}")


# ==================== 反光衣检测接口 ====================

@app.post("/detect/vest")
async def detect_vest(
    image: str = Query(..., description="Base64编码的图像"),
    confidence_threshold: float = Query(0.6, ge=0, le=1),
    channel_id: int = Query(0, description="通道ID"),
    auto_alert: bool = Query(False, description="是否自动生成告警")
):
    """
    反光衣检测

    检测画面中所有人员是否穿着反光衣
    """
    if detector is None or vest_classifier is None:
        raise HTTPException(status_code=503, detail="模型未就绪")

    try:
        start_time = time.time()
        image_arr = decode_image(image)

        person_dets = detector.detect(image_arr, conf_threshold=0.4, iou_threshold=0.45)
        persons = [
            {'bbox': r.bbox, 'confidence': r.confidence}
            for r in person_dets if r.class_name == 'person'
        ]

        vest_results = vest_classifier.detect(image_arr, persons)
        missing_vest = [v for v in vest_results if not v.has_vest]

        result_list = []
        for v in vest_results:
            result_list.append({
                'person_bbox': v.person_bbox,
                'has_vest': v.has_vest,
                'confidence': round(v.confidence, 4),
                'vest_color': v.vest_color
            })

        inference_time = (time.time() - start_time) * 1000

        response_data = {
            'person_count': len(persons),
            'vest_results': result_list,
            'missing_vest_count': len(missing_vest),
            'inference_time_ms': round(inference_time, 2)
        }

        if auto_alert and alert_generator and missing_vest:
            for miss in missing_vest:
                alert = alert_generator.generate(
                    {'class_name': 'vest_no', 'confidence': miss.confidence, 'bbox': miss.person_bbox},
                    channel_id=channel_id
                )
                if alert:
                    response_data.setdefault('alerts', []).append(alert.__dict__)

        return response_data

    except Exception as e:
        raise HTTPException(status_code=500, detail=f"反光衣检测失败: {str(e)}")


# ==================== 综合检测接口 ====================

@app.post("/detect/comprehensive")
async def comprehensive_detect(
    image: str = Query(..., description="Base64编码的图像"),
    channel_id: int = Query(0, description="通道ID"),
    enable_helmet: bool = Query(True),
    enable_vest: bool = Query(True),
    auto_alert: bool = Query(True)
):
    """
    综合安全检测

    同时执行：目标检测 + 安全帽检测 + 反光衣检测 + 告警生成
    """
    if detector is None:
        raise HTTPException(status_code=503, detail="检测模型未加载")

    try:
        start_time = time.time()
        image_arr = decode_image(image)

        # 目标检测
        det_results = detector.detect(image_arr, conf_threshold=0.45, iou_threshold=0.45)
        detections = [
            {
                'bbox': r.bbox,
                'confidence': round(r.confidence, 4),
                'class_name': r.class_name,
                'class_id': r.class_id
            }
            for r in det_results
        ]

        response = {
            'detections': detections,
            'detection_count': len(detections),
            'helmet_result': None,
            'vest_result': None,
            'alerts': [],
            'inference_time_ms': 0
        }

        # 安全帽检测
        if enable_helmet and helmet_classifier:
            persons = [{'bbox': r.bbox} for r in det_results if r.class_name == 'person']
            if persons:
                helmet_res = helmet_classifier.detect(image_arr, persons)
                response['helmet_result'] = {
                    'total': len(helmet_res),
                    'wearing_count': sum(1 for h in helmet_res if h.has_helmet),
                    'missing_count': sum(1 for h in helmet_res if not h.has_helmet),
                    'details': [
                        {'has_helmet': h.has_helmet, 'confidence': round(h.confidence, 4)}
                        for h in helmet_res
                    ]
                }

        # 反光衣检测
        if enable_vest and vest_classifier:
            persons = [{'bbox': r.bbox} for r in det_results if r.class_name == 'person']
            if persons:
                vest_res = vest_classifier.detect(image_arr, persons)
                response['vest_result'] = {
                    'total': len(vest_res),
                    'wearing_count': sum(1 for v in vest_res if v.has_vest),
                    'missing_count': sum(1 for v in vest_res if not v.has_vest),
                    'details': [
                        {'has_vest': v.has_vest, 'confidence': round(v.confidence, 4)}
                        for v in vest_res
                    ]
                }

        # 告警生成
        if auto_alert and alert_generator:
            for det in detections:
                alert = alert_generator.generate(det, channel_id)
                if alert:
                    response['alerts'].append(alert.__dict__)

        response['inference_time_ms'] = round((time.time() - start_time) * 1000, 2)
        return response

    except Exception as e:
        raise HTTPException(status_code=500, detail=f"综合检测失败: {str(e)}")


# ==================== 告警规则管理 ====================

@app.get("/alert-rules")
async def get_alert_rules():
    """获取当前生效的告警规则"""
    if alert_generator is None:
        return {'rules': []}

    return {
        'rules': [
            {
                'id': r.rule_id,
                'rule_name': r.rule_name,
                'detect_types': r.detect_types,
                'channel_ids': r.channel_ids,
                'confidence_min': r.confidence_min,
                'alert_level': r.alert_level,
                'suppress_duration': r.suppress_duration
            } for r in alert_generator.rules
        ]
    }


@app.post("/alert-rules/reload")
async def reload_alert_rules(rules: List[Dict[str, Any]]):
    """重新加载告警规则"""
    if alert_generator is None:
        raise HTTPException(status_code=503, detail="告警生成器未初始化")

    alert_generator.load_rules(rules)
    return {'message': f'已加载 {len(rules)} 条告警规则'}


# ==================== 模型与类型信息 ====================

@app.get("/models")
async def list_models():
    """列出可用模型"""
    return {
        'detectors': [{
            'name': 'yolo11x',
            'type': 'object_detection',
            'classes': detector.CLASS_NAMES if detector else [],
            'loaded': detector is not None
        }],
        'classifiers': [
            {
                'name': 'helmet_classifier',
                'type': 'helmet_detection',
                'loaded': helmet_classifier is not None
            },
            {
                'name': 'vest_classifier',
                'type': 'vest_detection',
                'loaded': vest_classifier is not None
            }
        ]
    }


@app.get("/detect-types")
async def list_detect_types():
    """获取支持的检测类型"""
    return {
        'types': [
            {'code': 'person_intrusion', 'name': '人员入侵', 'description': '检测画面中的人员及入侵行为'},
            {'code': 'helmet_missing', 'name': '未戴安全帽', 'description': '检测人员是否佩戴安全帽'},
            {'code': 'vest_missing', 'name': '未穿反光衣', 'description': '检测人员是否穿反光衣'},
            {'code': 'vehicle_detection', 'name': '车辆检测', 'description': '检测各类车辆'},
            {'code': 'smoke_fire', 'name': '烟火检测', 'description': '检测烟雾和火焰'},
            {'code': 'area_occupancy', 'name': '区域占用', 'description': '检测区域占用情况'},
            {'code': 'loitering', 'name': '徘徊滞留', 'description': '检测异常滞留行为'},
            {'code': 'fall_detection', 'name': '跌倒检测', 'description': '检测人员跌倒'},
        ],
        'helmet_colors': ['red', 'yellow', 'blue', 'white', 'orange'],
        'vest_colors': ['orange', 'yellow', 'green', 'blue', 'red']
    }


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(
        "app.main:app",
        host=os.getenv("HOST", "0.0.0.0"),
        port=int(os.getenv("PORT", "8004")),
        workers=1,
        loop="uvloop"
    )
