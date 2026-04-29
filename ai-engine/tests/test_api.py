"""
API接口集成测试

覆盖所有REST API端点的基本功能：
- 健康检查
- 模型列表
- 检测类型查询
- 检测接口（mock模式）
- 流管理接口
- 性能指标接口

运行方式:
    pytest tests/test_api.py -v
"""

import pytest
import numpy as np
import base64
import sys
import os
from httpx import AsyncClient, ASGITransport

sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..'))


@pytest.fixture
def sample_image_b64():
    """生成测试用Base64编码图像"""
    img = np.random.randint(0, 255, (640, 480, 3), dtype=np.uint8)
    _, buffer = cv2.imencode('.jpg', img) if 'cv2' in dir() else (None, None)
    if buffer is not None:
        return base64.b64encode(buffer.tobytes()).decode()
    return base64.b64encode(img.tobytes()).decode()


class TestHealthEndpoint:
    """健康检查端点测试"""

    @pytest.mark.asyncio
    async def test_health_check_returns_200(self):
        """GET /health 应返回200"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/health")
            assert response.status_code == 200
            data = response.json()
            assert "status" in data
            assert "components" in data
            assert "version" in data

    @pytest.mark.asyncio
    async def test_health_contains_components(self):
        """健康检查应包含各组件状态"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/health")
            data = response.json()
            components = data.get("components", {})
            expected_keys = ["detector", "helmet", "vest", "stream_processor"]
            for key in expected_keys:
                assert key in components, f"组件状态缺少 {key}"


class TestModelsEndpoint:
    """模型相关端点测试"""

    @pytest.mark.asyncio
    async def test_list_models_returns_structure(self):
        """GET /models 应返回正确的结构"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/models")
            assert response.status_code == 200
            data = response.json()
            assert "detectors" in data
            assert "classifiers" in data
            assert isinstance(data["detectors"], list)
            assert isinstance(data["classifiers"], list)

    @pytest.mark.asyncio
    async def test_detect_types_returns_all_types(self):
        """GET /detect-types 应返回所有12种检测类型"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/detect-types")
            assert response.status_code == 200
            data = response.json()
            types = data.get("types", [])
            assert len(types) == 12, f"应有12种检测类型，实际{len(types)}"

            type_codes = {t['code'] for t in types}
            expected_codes = {
                'person_intrusion', 'helmet_missing', 'vest_missing',
                'vehicle_detection', 'smoke_fire', 'area_occupancy',
                'loitering', 'fall_detection',
                'boundary_crossing', 'person_gathering', 'vehicle_parking',
                'face_recognition',
            }
            assert expected_codes.issubset(type_codes), f"缺少检测类型: {expected_codes - type_codes}"

            assert "helmet_colors" in data
            assert "vest_colors" in data


class TestDetectionEndpoints:
    """检测端点测试"""

    @pytest.mark.asyncio
    async def test_detect_without_model_returns_503(self):
        """无模型时POST /detect应返回503"""
        from app.main import app, detector
        original = detector
        try:
            import app.main as main_module
            main_module.detector = None
            transport = ASGITransport(app=app)
            async with AsyncClient(transport=transport, base_url="http://test") as client:
                response = await client.post("/detect", json={
                    "image": "data:image/png;base64," + base64.b64encode(b"fake").decode(),
                    "confidence_threshold": 0.5,
                })
                assert response.status_code == 503
        finally:
            import app.main as main_module
            main_module.detector = original

    @pytest.mark.asyncio
    async def test_detect_batch_endpoint_exists(self):
        """POST /detect/batch 端点存在性检查"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.post("/detect/batch", json={
                "images": ["fake"],
                "confidence_threshold": 0.5,
            })
            assert response.status_code in [200, 422, 503]


class TestStreamEndpoints:
    """视频流管理端点测试"""

    @pytest.mark.asyncio
    async def test_stream_status_returns_dict(self):
        """GET /streams/status 返回字典"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/streams/status")
            assert response.status_code == 200
            data = response.json()
            assert isinstance(data, dict)

    @pytest.mark.asyncio
    async def test_start_stream_requires_params(self):
        """POST /streams/start 需要必要参数"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.post("/streams/start")
            assert response.status_code == 422


class TestMetricsEndpoints:
    """性能指标端点测试"""

    @pytest.mark.asyncio
    async def test_metrics_dashboard_returns_dict(self):
        """GET /metrics/dashboard 返回字典"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/metrics/dashboard")
            assert response.status_code == 200
            assert isinstance(response.json(), (dict, list))

    @pytest.mark.asyncio
    async def test_metrics_history_accepts_limit(self):
        """GET /metrics/history/{metric} 接受limit参数"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/metrics/history/inference_latency?limit=50")
            assert response.status_code == 200
            assert isinstance(response.json(), list)


class TestAlertEndpoints:
    """告警相关端点测试"""

    @pytest.mark.asyncio
    async def test_alert_rules_returns_list(self):
        """GET /alert-rules 返回规则列表"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/alert-rules")
            assert response.status_code == 200
            data = response.json()
            assert "rules" in data
            assert isinstance(data["rules"], list)

    @pytest.mark.asyncio
    async def test_reload_alert_rules_works(self):
        """POST /alert-rules/reload 可以重新加载规则"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.post("/alert-rules/reload", json=[
                {"rule_name": "test_rule", "detect_types": ["helmet_missing"], "channel_ids": [], "confidence_min": 0.5, "alert_level": "warning", "suppress_duration": 30}
            ])
            assert response.status_code == 200


class TestGPUAndCacheEndpoints:
    """GPU和缓存端点测试"""

    @pytest.mark.asyncio
    async def test_gpu_info_returns_health(self):
        """GET /gpu/info 返回GPU健康状态"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/gpu/info")
            assert response.status_code == 200
            data = response.json()
            assert isinstance(data, dict)

    @pytest.mark.asyncio
    async def test_cache_stats_returns_stats(self):
        """GET /cache/stats 返回缓存统计"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.get("/cache/stats")
            assert response.status_code == 200
            assert isinstance(response.json(), dict)

    @pytest.mark.asyncio
    async def test_clear_cache_works(self):
        """POST /cache/clear 清除缓存"""
        from app.main import app
        transport = ASGITransport(app=app)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            response = await client.post("/cache/clear")
            assert response.status_code == 200
            assert "message" in response.json()


if __name__ == '__main__':
    pytest.main([__file__, '-v'])
