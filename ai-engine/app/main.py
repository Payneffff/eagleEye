"""
EagleEye AI Engine - FastAPI主应用
"""

import os
import time
import base64
import io
from contextlib import asynccontextmanager
from typing import Optional

import cv2
import numpy as np
from PIL import Image
from fastapi import FastAPI, HTTPException, BackgroundTasks
from fastapi.middleware.cors import CORSMiddleware

from app.models.detection import (
    DetectionRequest,
    DetectionResult,
    BatchDetectionRequest,
    BatchDetectionResult,
    Detection,
    BoundingBox
)
from app.core.detector import TensorRTDetector


# 全局检测器实例
detector: Optional[TensorRTDetector] = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    """应用生命周期管理"""
    global detector
    
    # 启动时加载模型
    print("正在加载AI模型...")
    engine_path = os.getenv("ENGINE_PATH", "models/yolo11x.engine")
    
    try:
        detector = TensorRTDetector(engine_path)
        print(f"模型加载完成: {engine_path}")
    except Exception as e:
        print(f"模型加载失败: {e}")
        # 开发模式下可以继续运行
        detector = None
    
    yield
    
    # 关闭时清理资源
    print("正在释放资源...")
    detector = None


app = FastAPI(
    title="EagleEye AI Engine",
    description="安防监控AI推理服务",
    version="1.0.0",
    lifespan=lifespan
)

# CORS配置
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


def decode_image(image_data: str) -> np.ndarray:
    """
    解码图像
    
    Args:
        image_data: Base64编码或URL
    
    Returns:
        解码后的图像数组
    """
    if image_data.startswith('http'):
        # 从URL加载
        import requests
        response = requests.get(image_data, timeout=10)
        image = Image.open(io.BytesIO(response.content))
        return cv2.cvtColor(np.array(image), cv2.COLOR_RGB2BGR)
    else:
        # Base64解码
        image_bytes = base64.b64decode(image_data)
        image = Image.open(io.BytesIO(image_bytes))
        return cv2.cvtColor(np.array(image), cv2.COLOR_RGB2BGR)


@app.get("/health")
async def health_check():
    """健康检查"""
    return {
        "status": "healthy",
        "model_loaded": detector is not None,
        "version": "1.0.0"
    }


@app.post("/detect", response_model=DetectionResult)
async def detect(request: DetectionRequest):
    """
    执行目标检测
    
    - **image**: Base64编码的图像或URL
    - **detect_types**: 指定检测类型 (可选)
    - **confidence_threshold**: 置信度阈值 (默认0.5)
    - **iou_threshold**: IoU阈值 (默认0.45)
    """
    if detector is None:
        raise HTTPException(status_code=503, detail="模型未加载")
    
    try:
        start_time = time.time()
        
        # 解码图像
        image = decode_image(request.image)
        
        # 执行检测
        results = detector.detect(
            image,
            conf_threshold=request.confidence_threshold,
            iou_threshold=request.iou_threshold
        )
        
        # 过滤检测类型
        if request.detect_types:
            results = [r for r in results if r.class_name in request.detect_types]
        
        inference_time = (time.time() - start_time) * 1000
        
        # 转换为响应格式
        detections = [
            Detection(
                bbox=BoundingBox(
                    x1=r.bbox[0],
                    y1=r.bbox[1],
                    x2=r.bbox[2],
                    y2=r.bbox[3]
                ),
                confidence=r.confidence,
                class_id=r.class_id,
                class_name=r.class_name
            )
            for r in results
        ]
        
        return DetectionResult(
            detections=detections,
            count=len(detections),
            inference_time_ms=inference_time
        )
    
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"检测失败: {str(e)}")


@app.post("/detect/batch", response_model=BatchDetectionResult)
async def detect_batch(request: BatchDetectionRequest):
    """批量检测"""
    if detector is None:
        raise HTTPException(status_code=503, detail="模型未加载")
    
    try:
        start_time = time.time()
        results = []
        
        for image_data in request.images:
            image = decode_image(image_data)
            det_results = detector.detect(
                image,
                conf_threshold=request.confidence_threshold,
                iou_threshold=request.iou_threshold
            )
            
            detections = [
                Detection(
                    bbox=BoundingBox(
                        x1=r.bbox[0],
                        y1=r.bbox[1],
                        x2=r.bbox[2],
                        y2=r.bbox[3]
                    ),
                    confidence=r.confidence,
                    class_id=r.class_id,
                    class_name=r.class_name
                )
                for r in det_results
            ]
            
            results.append(DetectionResult(
                detections=detections,
                count=len(detections),
                inference_time_ms=0  # 单独计算在批量中意义不大
            ))
        
        total_time = (time.time() - start_time) * 1000
        
        return BatchDetectionResult(
            results=results,
            total_time_ms=total_time
        )
    
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"批量检测失败: {str(e)}")


@app.get("/models")
async def list_models():
    """列出可用模型"""
    return {
        "detectors": [
            {
                "name": "yolo11x",
                "type": "object_detection",
                "classes": detector.CLASS_NAMES if detector else [],
                "loaded": detector is not None
            }
        ]
    }


@app.get("/detect-types")
async def list_detect_types():
    """获取支持的检测类型"""
    return {
        "types": [
            {"code": "person", "name": "人员检测", "description": "检测画面中的人员"},
            {"code": "vehicle", "name": "车辆检测", "description": "检测车辆"},
            {"code": "helmet", "name": "安全帽检测", "description": "检测人员是否佩戴安全帽"},
            {"code": "vest", "name": "反光衣检测", "description": "检测人员是否穿反光衣"},
        ]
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
