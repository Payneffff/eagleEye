"""
监控指标路由

提供性能指标查询接口：
- 仪表盘数据（实时汇总）
- 历史指标趋势
- 模型信息
- 检测类型定义
"""

from fastapi import APIRouter, HTTPException, Query
from typing import Optional

from app.models.response import (
    ModelListResponse, DetectTypesResponse,
    MetricsDashboard, GPUHealth, CacheStats,
)

router = APIRouter(prefix="/api/v1", tags=["Metrics"])


@router.get("/metrics/dashboard", summary="性能仪表盘")
async def get_dashboard():
    """
    获取AI引擎性能仪表盘数据

    包含：推理延迟(P50/P95/P99)、GPU使用率、缓存命中率、
    批处理效率、活跃流数等核心指标。
    """
    from app.main import perf_monitor, gpu_manager, batch_optimizer, detection_cache

    dashboard = {}
    if perf_monitor:
        dashboard = perf_monitor.get_dashboard()
    if gpu_manager:
        dashboard['gpu_health'] = gpu_manager.check_health()
    if batch_optimizer:
        dashboard['batch_stats'] = batch_optimizer.get_stats()
    if detection_cache:
        dashboard['cache_stats'] = detection_cache.get_stats()

    return dashboard or {}


@router.get("/metrics/history/{metric}", summary="指标历史")
async def get_metric_history(
    metric: str,
    limit: int = Query(200, ge=1, le=2000, description="返回条数"),
):
    """
    获取指定指标的历史数据

    支持的指标名：inference_latency, throughput, gpu_memory, cpu_usage 等
    """
    from app.main import perf_monitor
    if perf_monitor is None:
        return []
    return perf_monitor.get_recent(metric, limit)


@router.get("/models", response_model=ModelListResponse, summary="模型列表")
async def list_available_models():
    """列出当前已加载的所有AI模型及其状态"""
    from app.main import detector, helmet_classifier, vest_classifier

    return ModelListResponse(
        detectors=[{
            'name': 'yolo11x',
            'type': 'object_detection',
            'classes': detector.CLASS_NAMES if detector else [],
            'loaded': detector is not None,
        }] if detector else [],
        classifiers=[
            {'name': 'helmet_classifier', 'type': 'helmet_detection', 'loaded': helmet_classifier is not None},
            {'name': 'vest_classifier', 'type': 'vest_detection', 'loaded': vest_classifier is not None},
        ],
    )


@router.get("/detect-types", response_model=DetectTypesResponse, summary="检测类型")
async def list_detect_types():
    """返回支持的检测类型列表及其说明"""
    return DetectTypesResponse(
        types=[
            {'code': 'person_intrusion', 'name': '人员入侵', 'description': '检测画面中的人员及入侵行为'},
            {'code': 'helmet_missing', 'name': '未戴安全帽', 'description': '检测人员是否佩戴安全帽'},
            {'code': 'vest_missing', 'name': '未穿反光衣', 'description': '检测人员是否穿反光衣'},
            {'code': 'vehicle_detection', 'name': '车辆检测', 'description': '检测各类车辆'},
            {'code': 'smoke_fire', 'name': '烟火检测', 'description': '检测烟雾和火焰'},
            {'code': 'area_occupancy', 'name': '区域占用', 'description': '检测区域占用情况'},
            {'code': 'loitering', 'name': '徘徊滞留', 'description': '检测异常滞留行为'},
            {'code': 'fall_detection', 'name': '跌倒检测', 'description': '检测人员跌倒'},
        ],
        helmet_colors=['red', 'yellow', 'blue', 'white', 'orange'],
        vest_colors=['orange', 'yellow', 'green', 'blue', 'red'],
    )
