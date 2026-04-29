"""
健康检查路由
"""

from fastapi import APIRouter
from app.models.response import HealthResponse

router = APIRouter(prefix="/api/v1", tags=["Health"])


@router.get("/health", response_model=HealthResponse, summary="健康检查")
async def health_check():
    """
    检查AI引擎各组件健康状态

    返回整体状态及各子组件（检测器、分类器、流处理器等）的就绪情况。
    """
    from app.main import (
        detector, helmet_classifier, vest_classifier,
        stream_processor, batch_optimizer, alert_pusher,
    )

    return HealthResponse(
        status="healthy" if detector else "degraded",
        components={
            "detector": detector is not None,
            "helmet": helmet_classifier is not None,
            "vest": vest_classifier is not None,
            "stream_processor": stream_processor is not None,
            "batch_optimizer": batch_optimizer is not None and (not hasattr(batch_optimizer, '_running') or batch_optimizer._running),
            "alert_pusher": alert_pusher is not None and (not hasattr(alert_pusher, '_running') or alert_pusher._running),
        },
        version="1.0.0",
    )
