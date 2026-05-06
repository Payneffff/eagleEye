"""
EagleEye AI Engine - 生产级主应用

核心模块：
- 目标检测 (YOLO11 + TensorRT)
- 安全帽/反光衣分类
- 视频流处理器（多路RTSP并发）
- 模型管理器（热加载、版本管理）
- 性能监控器（实时指标仪表盘）
- GPU内存管理器（显存池化、OOM保护）
- 批量推理优化器（GPU利用率提升2-4倍）
- 检测结果缓存（TTL+LRU，减少重复推理）
- 实时告警推送（WebSocket广播）
- 告警生成器（规则匹配+抑制去重）

API端点：
  检测:     POST /detect, /detect/batch, /detect/helmet, /detect/vest, /detect/comprehensive
  推理:     GET  /models, /detect-types
  流处理:    POST /streams/start, /streams/stop, GET /streams/status
  模型管理:  POST /models/reload, GET /models/list, GET /models/{name}/info
  性能:      GET /metrics/dashboard, GET /metrics/history/{metric}, GET /metrics/prometheus
  GPU:       GET /gpu/info, POST /gpu/cleanup
  缓存:      POST /cache/clear, GET /cache/stats
  告警规则:  GET/POST /alert-rules, POST /alert-rules/reload
  WebSocket: WS  /ws/alerts (实时告警推送)
  健康检查:  GET /health
"""

import os
import time
import base64
import io
import asyncio
import logging
from contextlib import asynccontextmanager
from typing import Optional, List, Dict, Any
from functools import lru_cache

import cv2
import numpy as np
from PIL import Image
from fastapi import FastAPI, HTTPException, WebSocket, WebSocketDisconnect, Query, Depends, Security, Request
from fastapi.middleware.cors import CORSMiddleware
from fastapi.security import APIKeyHeader
from slowapi import Limiter
from slowapi.util import get_remote_address
from slowapi.errors import RateLimitExceeded
from fastapi.responses import JSONResponse

from app.models.detection import (
    DetectionRequest, DetectionResult,
    BatchDetectionRequest, BatchDetectionResult,
    Detection, BoundingBox,
)
from app.core.detector import Detector, DetectionResult as DetResult, TENSORRT_AVAILABLE
from app.core.helmet_classifier import HelmetClassifier
from app.core.vest_classifier import VestClassifier
from app.core.alert_generator import AlertGenerator, AlertRecord
from app.core.stream_processor import VideoStreamProcessor, StreamConfig, create_rtsp_url
from app.core.model_manager import ModelManager
from app.core.performance_monitor import PerformanceMonitor
from app.core.gpu_manager import GPUMemoryManager
from app.core.batch_optimizer import BatchInferenceOptimizer, BatchConfig, BatchItem, BatchResult
from app.core.detection_cache import DetectionCache
from app.core.alert_pusher import RealtimeAlertPusher, AlertMessage, SystemMessage
from app.config import get_config

logger = logging.getLogger(__name__)

API_KEY_NAME = "X-API-Key"
api_key_header = APIKeyHeader(name=API_KEY_NAME, auto_error=False)

ALLOWED_IMAGE_DOMAINS = os.getenv("ALLOWED_IMAGE_DOMAINS", "").split(",") if os.getenv("ALLOWED_IMAGE_DOMAINS") else []
MAX_IMAGE_SIZE_MB = int(os.getenv("MAX_IMAGE_SIZE_MB", "10"))
MAX_IMAGE_PIXELS = int(os.getenv("MAX_IMAGE_PIXELS", "4096"))

DETECT_TYPES = [
    {"code": "person_intrusion", "name": "人员入侵", "description": "检测画面中的人员及入侵行为"},
    {"code": "helmet_missing", "name": "未戴安全帽", "description": "检测人员是否佩戴安全帽"},
    {"code": "vest_missing", "name": "未穿反光衣", "description": "检测人员是否穿反光衣"},
    {"code": "vehicle_detection", "name": "车辆检测", "description": "检测各类车辆"},
    {"code": "smoke_fire", "name": "烟火检测", "description": "检测烟雾和火焰"},
    {"code": "area_occupancy", "name": "区域占用", "description": "检测区域占用情况"},
    {"code": "loitering", "name": "徘徊滞留", "description": "检测异常滞留行为"},
    {"code": "fall_detection", "name": "跌倒检测", "description": "检测人员跌倒"},
    {"code": "boundary_crossing", "name": "越界检测", "description": "检测越线行为"},
    {"code": "person_gathering", "name": "人员聚集", "description": "检测人员聚集"},
    {"code": "vehicle_parking", "name": "车辆违停", "description": "检测违规停车"},
    {"code": "face_recognition", "name": "人脸识别", "description": "人脸检测与识别"},
]


class EngineState:
    def __init__(self):
        self.detector: Optional[TensorRTDetector] = None
        self.helmet_classifier: Optional[HelmetClassifier] = None
        self.vest_classifier: Optional[VestClassifier] = None
        self.alert_generator: Optional[AlertGenerator] = None
        self.stream_processor: Optional[VideoStreamProcessor] = None
        self.model_manager: Optional[ModelManager] = None
        self.perf_monitor: Optional[PerformanceMonitor] = None
        self.gpu_manager: Optional[GPUMemoryManager] = None
        self.batch_optimizer: Optional[BatchInferenceOptimizer] = None
        self.detection_cache: Optional[DetectionCache] = None
        self.alert_pusher: Optional[RealtimeAlertPusher] = None
        self.config = None
        self._initialized = False

    @property
    def is_ready(self) -> bool:
        return self._initialized and self.detector is not None


state = EngineState()


async def verify_api_key(api_key: str = Security(api_key_header)):
    if not os.getenv("API_KEYS"):
        return True
    valid_keys = os.getenv("API_KEYS", "").split(",")
    if not api_key or api_key not in valid_keys:
        raise HTTPException(status_code=401, detail="Invalid API key")
    return True


async def decode_image(image_data: str) -> np.ndarray:
    if len(image_data) > MAX_IMAGE_SIZE_MB * 1024 * 1024:
        raise HTTPException(status_code=413, detail=f"Image data exceeds {MAX_IMAGE_SIZE_MB}MB limit")

    if image_data.startswith(("http://", "https://")):
        if ALLOWED_IMAGE_DOMAINS:
            from urllib.parse import urlparse
            parsed = urlparse(image_data)
            if parsed.hostname not in ALLOWED_IMAGE_DOMAINS:
                raise HTTPException(status_code=400, detail="Image URL domain not allowed")

        import httpx
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                r = await client.get(image_data)
                r.raise_for_status()
                img_array = np.frombuffer(r.content, dtype=np.uint8)
                img = cv2.imdecode(img_array, cv2.IMREAD_COLOR)
                if img is None:
                    raise ValueError("Failed to decode image from URL")
                return img
        except httpx.HTTPError as e:
            raise HTTPException(status_code=400, detail=f"Failed to fetch image: {e}")

    raw = base64.b64decode(image_data)
    img_array = np.frombuffer(raw, dtype=np.uint8)
    img = cv2.imdecode(img_array, cv2.IMREAD_COLOR)
    if img is None:
        try:
            img = cv2.cvtColor(np.array(Image.open(io.BytesIO(raw))), cv2.COLOR_RGB2BGR)
        except Exception:
            raise HTTPException(status_code=400, detail="Invalid image data")

    h, w = img.shape[:2]
    if h > MAX_IMAGE_PIXELS or w > MAX_IMAGE_PIXELS:
        scale = MAX_IMAGE_PIXELS / max(h, w)
        img = cv2.resize(img, (int(w * scale), int(h * scale)))

    return img


@asynccontextmanager
async def lifespan(app: FastAPI):
    global state

    logger.info("=" * 60)
    logger.info("EagleEye AI Engine v1.0 Starting...")
    logger.info(f"TensorRT available: {TENSORRT_AVAILABLE}")
    logger.info("=" * 60)

    cfg = get_config()
    state.config = cfg

    state.perf_monitor = PerformanceMonitor()
    state.perf_monitor.start(interval=5.0)
    logger.info("[OK] Performance monitor started")

    state.gpu_manager = GPUMemoryManager(
        warning_threshold=cfg.gpu.warning_threshold,
        critical_threshold=cfg.gpu.critical_threshold,
    )
    logger.info("[OK] GPU memory manager initialized")

    models_dir = os.getenv("MODELS_DIR", "models")
    state.model_manager = ModelManager(models_dir=models_dir)

    def load_detector(path):
        return Detector(path, input_size=tuple(cfg.model.input_size))

    def load_helmet(path):
        return HelmetClassifier(path)

    def load_vest(path):
        return VestClassifier(path)

    state.model_manager.register_loader('tensorrt', load_detector)
    state.model_manager.register_loader('onnx', lambda p: HelmetClassifier(p) if 'helmet' in p.lower() else VestClassifier(p))
    logger.info("[OK] Model manager initialized")

    engine_path = os.getenv("ENGINE_PATH", cfg.model.detector_path)
    try:
        result = state.model_manager.load_model('main_detector', engine_path, '1.0.0')
        state.detector = state.model_manager.get_model('main_detector')
        logger.info(f"[OK] Detector loaded in {result.load_time_ms:.0f}ms")
    except Exception as e:
        logger.warning(f"[WARN] Detector loading failed (fallback mode): {e}")

    try:
        helmet_path = cfg.model.helmet_model_path or os.getenv("HELMET_MODEL_PATH", "models/helmet_classifier.onnx")
        state.model_manager.load_model('helmet', helmet_path, '1.0.0')
        state.helmet_classifier = state.model_manager.get_model('helmet')
        logger.info("[OK] Helmet classifier loaded")
    except Exception as e:
        logger.warning(f"[WARN] Helmet classifier loading failed: {e}")

    try:
        vest_path = cfg.model.vest_model_path or os.getenv("VEST_MODEL_PATH", "models/vest_classifier.onnx")
        state.model_manager.load_model('vest', vest_path, '1.0.0')
        state.vest_classifier = state.model_manager.get_model('vest')
        logger.info("[OK] Vest classifier loaded")
    except Exception as e:
        logger.warning(f"[WARN] Vest classifier loading failed: {e}")

    state.alert_generator = AlertGenerator()
    default_rules = [
        {"rule_name": "人员入侵告警", "rule_type": "person_intrusion", "alert_level": "high", "suppress_enabled": True, "suppress_duration": 60},
        {"rule_name": "未戴安全帽告警", "rule_type": "helmet_missing", "alert_level": "high", "suppress_enabled": True, "suppress_duration": 60},
        {"rule_name": "未穿反光衣告警", "rule_type": "vest_missing", "alert_level": "high", "suppress_enabled": True, "suppress_duration": 60},
        {"rule_name": "车辆检测告警", "rule_type": "vehicle_detection", "alert_level": "medium", "suppress_enabled": True, "suppress_duration": 120},
        {"rule_name": "烟火检测告警", "rule_type": "smoke_fire", "alert_level": "critical", "suppress_enabled": True, "suppress_duration": 30},
        {"rule_name": "区域占用告警", "rule_type": "area_occupancy", "alert_level": "medium", "suppress_enabled": True, "suppress_duration": 120},
        {"rule_name": "徘徊滞留告警", "rule_type": "loitering", "alert_level": "medium", "suppress_enabled": True, "suppress_duration": 180},
        {"rule_name": "跌倒检测告警", "rule_type": "fall_detection", "alert_level": "critical", "suppress_enabled": True, "suppress_duration": 30},
    ]
    state.alert_generator.load_rules(default_rules)
    logger.info(f"Loaded {len(default_rules)} default alert rules")
    state.stream_processor = VideoStreamProcessor()

    batch_config = BatchConfig(
        max_batch_size=cfg.inference.batch_size,
        max_wait_ms=cfg.inference.batch_wait_ms,
        target_fps=cfg.inference.target_fps,
    )
    state.batch_optimizer = BatchInferenceOptimizer(config=batch_config)
    if state.detector:
        state.batch_optimizer.set_detector(state.detector)
    state.batch_optimizer.start()
    logger.info(f"[OK] Batch optimizer started (batch_size={batch_config.max_batch_size})")

    state.detection_cache = DetectionCache(
        max_size=cfg.inference.cache_max_size,
        default_ttl=cfg.inference.cache_ttl,
    )
    logger.info(f"[OK] Detection cache initialized ({cfg.inference.cache_max_size} entries, TTL={cfg.inference.cache_ttl}s)")

    state.alert_pusher = RealtimeAlertPusher()
    await state.alert_pusher.start()
    logger.info("[OK] Real-time alert pusher started")

    state._initialized = True
    logger.info("=" * 60)
    logger.info("EagleEye AI Engine Ready!")
    logger.info("=" * 60)

    yield

    logger.info("Shutting down...")
    if state.stream_processor:
        state.stream_processor.stop()
    if state.batch_optimizer:
        state.batch_optimizer.stop()
    if state.perf_monitor:
        state.perf_monitor.stop()
    if state.alert_pusher:
        await state.alert_pusher.stop()
    if state.gpu_manager:
        state.gpu_manager.cleanup(aggressive=True)
    logger.info("All resources released.")


app = FastAPI(
    title="EagleEye AI Engine",
    description="安防监控AI推理服务 v1.0 - 生产级 | 支持多路视频流、批量推理、模型热加载、性能监控",
    version="1.0.0",
    lifespan=lifespan,
)

cors_origins = os.getenv("CORS_ORIGINS", "*")
app.add_middleware(
    CORSMiddleware,
    allow_origins=cors_origins.split(",") if cors_origins != "*" else ["*"],
    allow_credentials=False,
    allow_methods=["*"],
    allow_headers=["*"],
)

limiter = Limiter(key_func=get_remote_address)
app.state.limiter = limiter


@app.exception_handler(RateLimitExceeded)
async def rate_limit_handler(request: Request, exc: RateLimitExceeded):
    return JSONResponse(status_code=429, content={"detail": "Rate limit exceeded"})


def _run_sync_inference(detector, image, conf_threshold, iou_threshold):
    return detector.detect(image, conf_threshold, iou_threshold)


@app.get("/health")
async def health_check():
    return {
        "status": "healthy" if state.is_ready else "degraded",
        "models_loaded": state.detector is not None,
        "gpu_available": state.gpu_manager is not None and state.gpu_manager._pynvml_available,
        "components": {
            "detector": state.detector is not None,
            "helmet": state.helmet_classifier is not None,
            "vest": state.vest_classifier is not None,
            "stream_processor": state.stream_processor is not None,
            "batch_optimizer": state.batch_optimizer is not None and state.batch_optimizer._running,
            "alert_pusher": state.alert_pusher is not None and state.alert_pusher._running,
        },
        "version": "1.0.0",
    }


@app.post("/detect", response_model=DetectionResult)
@limiter.limit("100/minute")
async def detect(request: Request, detection_request: DetectionRequest, _auth=Depends(verify_api_key)):
    if not state.is_ready:
        raise HTTPException(status_code=503, detail="检测模型未加载")

    start = time.time()
    image = await decode_image(detection_request.image)

    cached = state.detection_cache.get(image) if state.detection_cache else None
    if cached is not None:
        return DetectionResult(detections=cached, count=len(cached), inference_time_ms=0, cached=True)

    results = await asyncio.to_thread(
        _run_sync_inference, state.detector, image,
        detection_request.confidence_threshold, detection_request.iou_threshold,
    )
    inf_ms = (time.time() - start) * 1000

    if state.perf_monitor:
        state.perf_monitor.record_inference(inf_ms)
        state.perf_monitor.record_detection(len(results))

    detections = [
        Detection(bbox=BoundingBox(*r.bbox), confidence=r.confidence, class_id=r.class_id, class_name=r.class_name)
        for r in results
    ]

    if state.detection_cache:
        state.detection_cache.put(image, [d.model_dump() for d in detections])

    return DetectionResult(detections=detections, count=len(detections), inference_time_ms=inf_ms)


@app.post("/detect/batch", response_model=BatchDetectionResult)
@limiter.limit("30/minute")
async def detect_batch(request: Request, batch_request: BatchDetectionRequest, _auth=Depends(verify_api_key)):
    if not state.is_ready:
        raise HTTPException(status_code=503, detail="检测模型未加载")

    start = time.time()
    results = []
    for img_data in batch_request.images:
        image = await decode_image(img_data)
        s = time.time()
        dets = await asyncio.to_thread(
            _run_sync_inference, state.detector, image,
            batch_request.confidence_threshold, batch_request.iou_threshold,
        )
        det_list = [
            Detection(bbox=BoundingBox(*r.bbox), confidence=r.confidence, class_id=r.class_id, class_name=r.class_name)
            for r in dets
        ]
        results.append(DetectionResult(detections=det_list, count=len(det_list), inference_time_ms=(time.time() - s) * 1000))

    total_ms = (time.time() - start) * 1000
    if state.perf_monitor:
        state.perf_monitor.record_inference(total_ms / max(len(batch_request.images), 1))
    return BatchDetectionResult(results=results, total_time_ms=total_ms)


@app.post("/detect/helmet")
@limiter.limit("60/minute")
async def detect_helmet(
    request: Request,
    image: str = Query(..., description="Base64编码图像或URL"),
    confidence_threshold: float = Query(0.6, ge=0, le=1),
    channel_id: int = Query(0),
    auto_alert: bool = Query(False),
):
    if state.detector is None or state.helmet_classifier is None:
        raise HTTPException(status_code=503, detail="模型未就绪")

    start = time.time()
    image_arr = await decode_image(image)
    person_dets = await asyncio.to_thread(
        _run_sync_inference, state.detector, image_arr, 0.4, 0.45,
    )
    person_list = [{'bbox': r.bbox} for r in person_dets if r.class_name == 'person']
    helmet_results = state.helmet_classifier.detect(image_arr, person_list)
    missing = [h for h in helmet_results if not h.has_helmet]
    inf_ms = (time.time() - start) * 1000

    resp = {
        'person_count': len(person_list),
        'helmet_results': [
            {'person_bbox': h.person_bbox, 'has_helmet': h.has_helmet, 'confidence': round(h.confidence, 4)}
            for h in helmet_results
        ],
        'missing_helmet_count': len(missing),
        'inference_time_ms': round(inf_ms, 2),
    }

    if auto_alert and state.alert_generator and missing:
        for m in missing:
            a = state.alert_generator.generate(
                {'class_name': 'helmet_no', 'confidence': m.confidence, 'bbox': m.person_bbox}, channel_id,
            )
            if a and state.alert_pusher:
                await state.alert_pusher.push_alert(AlertMessage(
                    alert_no=a.alert_no, alert_type='helmet_missing', channel_id=channel_id,
                    channel_name=f'通道{channel_id}', title=a.alert_title, content=a.alert_content,
                    level=a.alert_level, confidence=a.confidence, snapshot_url=a.snapshot_url,
                    bbox=a.bbox, timestamp=time.time(),
                ))
            if a:
                resp.setdefault('alerts', []).append(a.__dict__)

    return resp


@app.post("/detect/vest")
@limiter.limit("60/minute")
async def detect_vest(
    request: Request,
    image: str = Query(..., description="Base64编码图像或URL"),
    confidence_threshold: float = Query(0.6, ge=0, le=1),
    channel_id: int = Query(0),
    auto_alert: bool = Query(False),
):
    if state.detector is None or state.vest_classifier is None:
        raise HTTPException(status_code=503, detail="模型未就绪")

    start = time.time()
    image_arr = await decode_image(image)
    person_dets = await asyncio.to_thread(
        _run_sync_inference, state.detector, image_arr, 0.4, 0.45,
    )
    person_list = [{'bbox': r.bbox} for r in person_dets if r.class_name == 'person']
    vest_results = state.vest_classifier.detect(image_arr, person_list)
    missing = [v for v in vest_results if not v.has_vest]
    inf_ms = (time.time() - start) * 1000

    resp = {
        'person_count': len(person_list),
        'vest_results': [
            {'person_bbox': v.person_bbox, 'has_vest': v.has_vest, 'confidence': round(v.confidence, 4)}
            for v in vest_results
        ],
        'missing_vest_count': len(missing),
        'inference_time_ms': round(inf_ms, 2),
    }

    if auto_alert and state.alert_generator and missing:
        for m in missing:
            a = state.alert_generator.generate(
                {'class_name': 'vest_no', 'confidence': m.confidence, 'bbox': m.person_bbox}, channel_id,
            )
            if a and state.alert_pusher:
                await state.alert_pusher.push_alert(AlertMessage(
                    alert_no=a.alert_no, alert_type='vest_missing', channel_id=channel_id,
                    channel_name=f'通道{channel_id}', title=a.alert_title, content=a.alert_content,
                    level=a.alert_level, confidence=a.confidence, snapshot_url=a.snapshot_url,
                    bbox=a.bbox, timestamp=time.time(),
                ))

    return resp


@app.post("/detect/comprehensive")
@limiter.limit("30/minute")
async def comprehensive_detect(
    request: Request,
    image: str = Query(..., description="Base64编码图像或URL"),
    channel_id: int = Query(0),
    enable_helmet: bool = Query(True),
    enable_vest: bool = Query(True),
    auto_alert: bool = Query(True),
):
    if state.detector is None:
        raise HTTPException(status_code=503, detail="检测模型未加载")

    start = time.time()
    image_arr = await decode_image(image)
    det_results = await asyncio.to_thread(
        _run_sync_inference, state.detector, image_arr, 0.45, 0.45,
    )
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

    if enable_helmet and state.helmet_classifier and persons:
        hr = state.helmet_classifier.detect(image_arr, persons)
        response['helmet_result'] = {
            'total': len(hr),
            'wearing_count': sum(1 for h in hr if h.has_helmet),
            'missing_count': sum(1 for h in hr if not h.has_helmet),
        }
        if auto_alert and state.alert_generator:
            for h in hr:
                if not h.has_helmet:
                    a = state.alert_generator.generate(
                        {'class_name': 'helmet_no', 'confidence': h.confidence, 'bbox': h.person_bbox}, channel_id,
                    )
                    if a:
                        response['alerts'].append(a.__dict__)

    if enable_vest and state.vest_classifier and persons:
        vr = state.vest_classifier.detect(image_arr, persons)
        response['vest_result'] = {
            'total': len(vr),
            'wearing_count': sum(1 for v in vr if v.has_vest),
            'missing_count': sum(1 for v in vr if not v.has_vest),
        }

    response['inference_time_ms'] = round((time.time() - start) * 1000, 2)
    return response


@app.post("/streams/start")
async def start_stream(channel_id: int, source_url: str, fps: float = 10.0, resize_width: int = 640, _auth=Depends(verify_api_key)):
    if state.stream_processor is None:
        raise HTTPException(status_code=500, detail="Stream processor not initialized")
    config = StreamConfig(channel_id=channel_id, source_url=source_url, fps=fps, resize_width=resize_width or None)
    success = state.stream_processor.add_stream(config)
    if not success:
        raise HTTPException(status_code=400, detail=f"Channel {channel_id} already exists")
    return {"message": f"Stream {channel_id} started", "config": {"source_url": source_url, "fps": fps}}


@app.post("/streams/stop")
async def stop_stream(channel_id: int, _auth=Depends(verify_api_key)):
    if state.stream_processor is None or not state.stream_processor.remove_stream(channel_id):
        raise HTTPException(status_code=404, detail=f"Channel {channel_id} not found")
    return {"message": f"Stream {channel_id} stopped"}


@app.get("/streams/status")
async def get_streams_status():
    if state.stream_processor is None:
        return {"active_streams": 0}
    return state.stream_processor.get_status()


@app.post("/models/reload")
async def reload_models(_auth=Depends(verify_api_key)):
    if state.model_manager is None:
        raise HTTPException(status_code=500, detail="Model manager not initialized")
    results = state.model_manager.reload_all()
    return {"results": {k: {'success': v.success, 'message': v.message, 'time_ms': v.load_time_ms} for k, v in results.items()}}


@app.get("/models/list")
async def list_models():
    if state.model_manager is None:
        return []
    return state.model_manager.list_models()


@app.get("/models/{name}/info")
async def get_model_info(name: str):
    if state.model_manager is None:
        raise HTTPException(status_code=500, detail="Model manager not initialized")
    info = state.model_manager.get_model_info(name)
    if not info:
        raise HTTPException(status_code=404, detail=f"Model '{name}' not found")
    return info


@app.get("/metrics/dashboard")
async def get_dashboard():
    if state.perf_monitor is None:
        return {}
    dashboard = state.perf_monitor.get_dashboard()
    if state.gpu_manager:
        dashboard['gpu_health'] = state.gpu_manager.check_health()
    if state.batch_optimizer:
        dashboard['batch_stats'] = state.batch_optimizer.get_stats()
    if state.detection_cache:
        dashboard['cache_stats'] = state.detection_cache.get_stats()
    return dashboard


@app.get("/metrics/history/{metric}")
async def get_metric_history(metric: str, limit: int = 200):
    if state.perf_monitor is None:
        return []
    return state.perf_monitor.get_recent(metric, limit)


@app.get("/metrics/prometheus")
async def prometheus_metrics():
    try:
        from prometheus_client import generate_latest, CONTENT_TYPE_LATEST
        from starlette.responses import Response
        return Response(generate_latest(), media_type=CONTENT_TYPE_LATEST)
    except ImportError:
        raise HTTPException(status_code=501, detail="Prometheus client not installed")


@app.get("/gpu/info")
async def get_gpu_info():
    if state.gpu_manager is None:
        raise HTTPException(status_code=500, detail="GPU manager not initialized")
    return state.gpu_manager.check_health()


@app.post("/gpu/cleanup")
async def cleanup_gpu(aggressive: bool = False, _auth=Depends(verify_api_key)):
    if state.gpu_manager is None:
        raise HTTPException(status_code=500, detail="GPU manager not initialized")
    state.gpu_manager.cleanup(aggressive=aggressive)
    return {"message": "GPU cleanup completed", "aggressive": aggressive}


@app.post("/cache/clear")
async def clear_cache(channel_id: Optional[int] = None, _auth=Depends(verify_api_key)):
    if state.detection_cache is None:
        raise HTTPException(status_code=500, detail="Cache not initialized")
    state.detection_cache.invalidate(channel_id)
    return {"message": f"Cache cleared (channel={channel_id or 'all'})"}


@app.get("/cache/stats")
async def get_cache_stats():
    if state.detection_cache is None:
        return {}
    return state.detection_cache.get_stats()


@app.get("/alert-rules")
async def get_alert_rules():
    if state.alert_generator is None:
        return {'rules': []}
    return {'rules': [
        {
            'id': r.rule_id, 'rule_name': r.rule_name, 'detect_types': r.detect_types,
            'channel_ids': r.channel_ids, 'confidence_min': r.confidence_min,
            'alert_level': r.alert_level, 'suppress_duration': r.suppress_duration,
        }
        for r in state.alert_generator.rules
    ]}


@app.post("/alert-rules/reload")
async def reload_alert_rules(rules: List[Dict[str, Any]], _auth=Depends(verify_api_key)):
    if state.alert_generator is None:
        raise HTTPException(status_code=503, detail="Alert generator not initialized")
    state.alert_generator.load_rules(rules)
    return {'message': f'Loaded {len(rules)} rules'}


@app.websocket("/ws/alerts")
async def websocket_alerts(websocket: WebSocket, subscription: str = "all"):
    await websocket.accept()
    if state.alert_pusher:
        await state.alert_pusher.register(websocket, subscription)
    try:
        while True:
            data = await websocket.receive_text()
            if data == "ping":
                await websocket.send_json({"type": "pong"})
            elif data.startswith("subscribe:"):
                try:
                    ch_id = int(data.split(":")[1])
                    if state.alert_pusher:
                        await state.alert_pusher.subscribe_channel(websocket, ch_id)
                except (ValueError, IndexError):
                    await websocket.send_json({"type": "error", "message": "Invalid subscribe format"})
    except WebSocketDisconnect:
        if state.alert_pusher:
            await state.alert_pusher.unregister(websocket)


@app.get("/models")
async def list_available_models():
    return {
        'detectors': [
            {'name': 'yolo11x', 'type': 'object_detection', 'classes': state.detector.CLASS_NAMES if state.detector else [], 'loaded': state.detector is not None}
        ],
        'classifiers': [
            {'name': 'helmet_classifier', 'type': 'helmet_detection', 'loaded': state.helmet_classifier is not None},
            {'name': 'vest_classifier', 'type': 'vest_detection', 'loaded': state.vest_classifier is not None},
        ],
    }


@app.get("/detect-types")
async def list_detect_types():
    return {
        'types': DETECT_TYPES,
        'helmet_colors': ['red', 'yellow', 'blue', 'white', 'orange'],
        'vest_colors': ['orange', 'yellow', 'green', 'blue', 'red'],
    }


if __name__ == "__main__":
    import uvicorn
    cfg = get_config()
    loop = "uvloop"
    try:
        import uvloop as _uvloop  # noqa: F401
    except ImportError:
        loop = "asyncio"
    uvicorn.run(
        "app.main:app",
        host=os.getenv("HOST", cfg.server.host),
        port=int(os.getenv("PORT", str(cfg.server.port))),
        workers=1,
        loop=loop,
    )
