"""
检测API路由

提供目标检测相关的RESTful接口：
- 单图检测
- 批量检测
- 安全帽检测
- 反光衣检测
- 综合安全检测
"""

from fastapi import APIRouter, HTTPException, Query
from typing import Optional, List
import time
import base64
import io
import cv2
import numpy as np
from PIL import Image

from app.models.detection import (
    DetectionRequest, DetectionResult,
    BatchDetectionRequest, BatchDetectionResult,
    Detection, BoundingBox,
)
from app.core.detector import TensorRTDetector, DetectionResult as DetResult
from app.core.helmet_classifier import HelmetClassifier
from app.core.vest_classifier import VestClassifier
from app.core.alert_generator import AlertGenerator, AlertRecord
from app.core.alert_pusher import RealtimeAlertPusher, AlertMessage

router = APIRouter(prefix="/api/v1", tags=["Detection"])


def decode_image(image_data: str) -> np.ndarray:
    """解码Base64/URL图像为numpy数组(BGR)"""
    if image_data.startswith('http'):
        import requests
        r = requests.get(image_data, timeout=10)
        return cv2.cvtColor(np.array(Image.open(io.BytesIO(r.content))), cv2.COLOR_RGB2BGR)
    return cv2.cvtColor(np.array(Image.open(io.BytesIO(base64.b64decode(image_data)))), cv2.COLOR_RGB2BGR)


def _get_detector():
    from app.main import detector
    if detector is None:
        raise HTTPException(status_code=503, detail="检测模型未加载")
    return detector


def _get_helmet_cls():
    from app.main import helmet_classifier
    return helmet_classifier


def _get_vest_cls():
    from app.main import vest_classifier
    return vest_classifier


def _get_alert_gen():
    from app.main import alert_generator
    return alert_generator


def _get_alert_pusher():
    from app.main import alert_pusher
    return alert_pusher


def _get_perf_monitor():
    from app.main import perf_monitor
    return perf_monitor


@router.post("/detect", response_model=DetectionResult, summary="执行目标检测")
async def detect(request: DetectionRequest):
    """
    执行目标检测

    - **image**: Base64编码的图像或URL
    - **detect_types**: 指定检测类型(可选)
    - **confidence_threshold**: 置信度阈值 (默认0.5)
    - **iou_threshold**: IoU阈值 (默认0.45)
    """
    det = _get_detector()
    start = time.time()
    image = decode_image(request.image)
    results = det.detect(image, request.confidence_threshold, request.iou_threshold)
    inf_ms = (time.time() - start) * 1000

    pm = _get_perf_monitor()
    if pm:
        pm.record_inference(inf_ms)
        pm.record_detection(len(results))

    detections = [
        Detection(bbox=BoundingBox(*r.bbox), confidence=r.confidence, class_id=r.class_id, class_name=r.class_name)
        for r in results
    ]
    return DetectionResult(detections=detections, count=len(detections), inference_time_ms=inf_ms)


@router.post("/detect/batch", response_model=BatchDetectionResult, summary="批量目标检测")
async def detect_batch(request: BatchDetectionRequest):
    """批量执行目标检测，支持多张图片同时检测"""
    det = _get_detector()
    start = time.time()
    results = []

    for img_data in request.images:
        image = decode_image(img_data)
        s = time.time()
        dets = det.detect(image, request.confidence_threshold, request.iou_threshold)
        det_list = [
            Detection(bbox=BoundingBox(*r.bbox), confidence=r.confidence, class_id=r.class_id, class_name=r.class_name)
            for r in dets
        ]
        results.append(DetectionResult(detections=det_list, count=len(det_list), inference_time_ms=(time.time()-s)*1000))

    total_ms = (time.time() - start) * 1000
    pm = _get_perf_monitor()
    if pm:
        pm.record_inference(total_ms / max(len(request.images), 1))
    return BatchDetectionResult(results=results, total_time_ms=total_ms)


@router.post("/detect/helmet", summary="安全帽检测")
async def detect_helmet(
    image: str = Query(..., description="Base64编码图像"),
    confidence_threshold: float = Query(0.6, description="置信度阈值"),
    channel_id: int = Query(0, description="通道ID"),
    auto_alert: bool = Query(False, description="自动生成告警"),
):
    """检测人员是否佩戴安全帽"""
    det = _get_detector()
    hc = _get_helmet_cls()
    if hc is None:
        raise HTTPException(status_code=503, detail="安全帽分类模型未加载")

    start = time.time()
    image_arr = decode_image(image)
    person_dets = [{'bbox': r.bbox} for r in det.detect(image_arr, 0.4, 0.45) if r.class_name == 'person']
    helmet_results = hc.detect(image_arr, person_dets)
    missing = [h for h in helmet_results if not h.has_helmet]
    inf_ms = (time.time() - start) * 1000

    resp = {
        'person_count': len(person_dets),
        'helmet_results': [
            {'person_bbox': h.person_bbox, 'has_helmet': h.has_helmet, 'confidence': round(h.confidence, 4)}
            for h in helmet_results
        ],
        'missing_helmet_count': len(missing),
        'inference_time_ms': round(inf_ms, 2),
    }

    if auto_alert:
        ag = _get_alert_gen()
        ap = _get_alert_pusher()
        if ag and missing and ap:
            for m in missing:
                a = ag.generate({'class_name': 'helmet_no', 'confidence': m.confidence, 'bbox': m.person_bbox}, channel_id)
                if a:
                    await ap.push_alert(AlertMessage(
                        alert_no=a.alert_no, alert_type='helmet_missing', channel_id=channel_id,
                        channel_name=f'通道{channel_id}', title=a.alert_title, content=a.alert_content,
                        level=a.alert_level, confidence=a.confidence, snapshot_url=a.snapshot_url,
                        bbox=a.bbox, timestamp=time.time(),
                    ))
                    resp.setdefault('alerts', []).append(a.__dict__)

    return resp


@router.post("/detect/vest", summary="反光衣检测")
async def detect_vest(
    image: str = Query(..., description="Base64编码图像"),
    confidence_threshold: float = Query(0.6, description="置信度阈值"),
    channel_id: int = Query(0, description="通道ID"),
    auto_alert: bool = Query(False, description="自动生成告警"),
):
    """检测人员是否穿着反光衣"""
    det = _get_detector()
    vc = _get_vest_cls()
    if vc is None:
        raise HTTPException(status_code=503, detail="反光衣分类模型未加载")

    start = time.time()
    image_arr = decode_image(image)
    person_dets = [{'bbox': r.bbox} for r in det.detect(image_arr, 0.4, 0.45) if r.class_name == 'person']
    vest_results = vc.detect(image_arr, person_dets)
    missing = [v for v in vest_results if not v.has_vest]
    inf_ms = (time.time() - start) * 1000

    resp = {
        'person_count': len(person_dets),
        'vest_results': [
            {'person_bbox': v.person_bbox, 'has_vest': v.has_vest, 'confidence': round(v.confidence, 4)}
            for v in vest_results
        ],
        'missing_vest_count': len(missing),
        'inference_time_ms': round(inf_ms, 2),
    }

    if auto_alert:
        ag = _get_alert_gen()
        ap = _get_alert_pusher()
        if ag and missing and ap:
            for m in missing:
                a = ag.generate({'class_name': 'vest_no', 'confidence': m.confidence, 'bbox': m.person_bbox}, channel_id)
                if a:
                    await ap.push_alert(AlertMessage(
                        alert_no=a.alert_no, alert_type='vest_missing', channel_id=channel_id,
                        channel_name=f'通道{channel_id}', title=a.alert_title, content=a.alert_content,
                        level=a.alert_level, confidence=a.confidence, snapshot_url=a.snapshot_url,
                        bbox=a.bbox, timestamp=time.time(),
                    ))

    return resp


@router.post("/detect/comprehensive", summary="综合安全检测")
async def comprehensive_detect(
    image: str = Query(..., description="Base64编码图像"),
    channel_id: int = Query(0, description="通道ID"),
    enable_helmet: bool = Query(True, description="启用安全帽检测"),
    enable_vest: bool = Query(True, description="启用反光衣检测"),
    auto_alert: bool = Query(True, description="自动生成告警"),
):
    """
    综合安全检测 - 一键全检

    同时进行目标检测、安全帽检测、反光衣检测，
    并可自动生成告警推送到前端。
    """
    det = _get_detector()
    start = time.time()
    image_arr = decode_image(image)
    det_results = det.detect(image_arr, 0.45, 0.45)

    detections = [
        {'bbox': r.bbox, 'confidence': round(r.confidence, 4), 'class_name': r.class_name, 'class_id': r.class_id}
        for r in det_results
    ]

    response = {
        'detections': detections,
        'detection_count': len(detections),
        'helmet_result': None,
        'vest_result': None,
        'alerts': [],
        'inference_time_ms': 0,
    }

    persons = [{'bbox': r.bbox} for r in det_results if r.class_name == 'person']

    hc = _get_helmet_cls()
    vc = _get_vest_cls()
    ag = _get_alert_gen()

    if enable_helmet and hc and persons:
        hr = hc.detect(image_arr, persons)
        response['helmet_result'] = {
            'total': len(hr),
            'wearing_count': sum(1 for h in hr if h.has_helmet),
            'missing_count': sum(1 for h in hr if not h.has_helmet),
        }
        if auto_alert and ag:
            ap = _get_alert_pusher()
            for h in hr:
                if not h.has_helmet:
                    a = ag.generate({'class_name': 'helmet_no', 'confidence': h.confidence, 'bbox': h.person_bbox}, channel_id)
                    if a:
                        response['alerts'].append(a.__dict__)
                        if ap:
                            await ap.push_alert(AlertMessage(
                                alert_no=a.alert_no, alert_type='helmet_missing', channel_id=channel_id,
                                channel_name=f'通道{channel_id}', title=a.alert_title, content=a.alert_content,
                                level=a.alert_level, confidence=a.confidence, snapshot_url=a.snapshot_url,
                                bbox=a.bbox, timestamp=time.time(),
                            ))

    if enable_vest and vc and persons:
        vr = vc.detect(image_arr, persons)
        response['vest_result'] = {
            'total': len(vr),
            'wearing_count': sum(1 for v in vr if v.has_vest),
            'missing_count': sum(1 for v in vr if not v.has_vest),
        }
        if auto_alert and ag:
            ap = _get_alert_pusher()
            for v in vr:
                if not v.has_vest:
                    a = ag.generate({'class_name': 'vest_no', 'confidence': v.confidence, 'bbox': v.person_bbox}, channel_id)
                    if a:
                        response['alerts'].append(a.__dict__)
                        if ap:
                            await ap.push_alert(AlertMessage(
                                alert_no=a.alert_no, alert_type='vest_missing', channel_id=channel_id,
                                channel_name=f'通道{channel_id}', title=a.alert_title, content=a.alert_content,
                                level=a.alert_level, confidence=a.confidence, snapshot_url=a.snapshot_url,
                                bbox=a.bbox, timestamp=time.time(),
                            ))

    response['inference_time_ms'] = round((time.time() - start) * 1000, 2)
    return response
