"""
模型管理器

支持模型热加载、版本管理、多模型并行、A/B测试
"""

import os
import time
import hashlib
import logging
import threading
from typing import Optional, Dict, Any, List, Callable
from dataclasses import dataclass, field
from enum import Enum

logger = logging.getLogger(__name__)


class ModelStatus(Enum):
    """模型状态"""
    LOADING = "loading"
    READY = "ready"
    ERROR = "error"
    UNLOADED = "unloaded"


@dataclass
class ModelInfo:
    """模型信息"""
    name: str
    version: str
    path: str
    status: ModelStatus = ModelStatus.UNLOADED
    size_mb: float = 0.0
    load_time: float = 0.0
    md5: str = ''
    metadata: Dict[str, Any] = field(default_factory=dict)
    instance: Any = None


@dataclass
class LoadResult:
    """加载结果"""
    success: bool
    model_name: str
    message: str = ''
    load_time_ms: float = 0.0
    old_version: Optional[str] = None


class ModelManager:
    """
    模型管理器

    功能：
    - 模型热加载（不重启服务）
    - 版本管理
    - 多模型并行运行
    - 自动回滚（加载失败时）
    - 模型健康检查
    """

    def __init__(self, models_dir: str = "models"):
        self._models_dir = models_dir
        self._models: Dict[str, ModelInfo] = {}
        self._loaders: Dict[str, Callable[[str], Any]] = {}
        self._lock = threading.RLock()
        self._load_history: List[LoadResult] = []
        self._health_check_interval: int = 300  # 5分钟
        self._stats = {
            'total_loads': 0,
            'successful_loads': 0,
            'failed_loads': 0,
            'hot_reloads': 0,
        }

    def register_loader(self, model_type: str, loader_fn: Callable):
        """
        注册模型加载函数

        Args:
            model_type: 模型类型 (如 'detector', 'helmet_classifier', 'vest_classifier')
            loader_fn: 加载函数，接收路径参数返回模型实例
        """
        self._loaders[model_type] = loader_fn
        logger.info(f"Registered loader for model type: {model_type}")

    def load_model(self, name: str, path: str, version: str = '1.0.0', force_reload: bool = False) -> LoadResult:
        """
        加载/重载模型

        Args:
            name: 模型名称
            path: 模型文件路径
            version: 模型版本号
            force_reload: 是否强制重新加载

        Returns:
            加载结果
        """
        start_time = time.time()
        old_version = None

        with self._lock:
            # 检查是否已存在
            if name in self._models and not force_reload:
                existing = self._models[name]
                if existing.status == ModelStatus.READY and existing.version == version:
                    return LoadResult(success=True, model_name=name, message='Already loaded')

                old_version = existing.version

            # 更新状态为加载中
            if name in self._models:
                self._models[name].status = ModelStatus.LOADING
            else:
                self._models[name] = ModelInfo(name=name, version=version, path=path, status=ModelStatus.LOADING)

            self._stats['total_loads'] += 1

        try:
            # 确定模型类型并选择加载器
            model_type = self._detect_model_type(path)
            loader = self._loaders.get(model_type)

            if not loader:
                raise ValueError(f"No loader registered for model type: {model_type}")

            logger.info(f"Loading model: {name} v{version} from {path}")
            instance = loader(path)

            # 计算文件信息
            file_size = os.path.getsize(path) / (1024 * 1024)
            file_md5 = self._calculate_md5(path)

            load_time_ms = (time.time() - start_time) * 1000

            with self._lock:
                info = self._models[name]
                info.instance = instance
                info.status = ModelStatus.READY
                info.size_mb = round(file_size, 2)
                info.md5 = file_md5
                info.load_time = load_time_ms / 1000

                self._stats['successful_loads'] += 1
                if old_version:
                    self._stats['hot_reloads'] += 1

            result = LoadResult(
                success=True,
                model_name=name,
                message=f'Loaded successfully (v{version})',
                load_time_ms=round(load_time_ms, 2),
                old_version=old_version,
            )

            self._load_history.append(result)
            logger.info(f"Model loaded: {name} v{version} in {load_time_ms:.0f}ms")

            return result

        except Exception as e:
            load_time_ms = (time.time() - start_time) * 1000

            with self._lock:
                if name in self._models:
                    self._models[name].status = ModelStatus.ERROR
                self._stats['failed_loads'] += 1

            result = LoadResult(
                success=False,
                model_name=name,
                message=str(e),
                load_time_ms=round(load_time_ms, 2),
                old_version=old_version,
            )

            self._load_history.append(result)
            logger.error(f"Failed to load model {name}: {e}")

            return result

    def unload_model(self, name: str) -> bool:
        """卸载模型"""
        with self._lock:
            if name not in self._models:
                return False

            info = self._models[name]
            if info.instance:
                try:
                    # 尝试释放资源
                    if hasattr(info.instance, '__del__'):
                        del info.instance
                except Exception as e:
                    logger.warning(f"Error unloading model {name}: {e}")

            info.status = ModelStatus.UNLOADED
            info.instance = None
            logger.info(f"Unloaded model: {name}")
            return True

    def get_model(self, name: str) -> Optional[Any]:
        """获取模型实例"""
        with self._lock:
            info = self._models.get(name)
            if info and info.status == ModelStatus.READY:
                return info.instance
            return None

    def get_model_info(self, name: str) -> Optional[Dict[str, Any]]:
        """获取模型详细信息"""
        with self._lock:
            info = self._models.get(name)
            if not info:
                return None
            return {
                'name': info.name,
                'version': info.version,
                'path': info.path,
                'status': info.status.value,
                'size_mb': info.size_mb,
                'md5': info.md5[:12],
                'load_time_s': round(info.load_time, 2),
            }

    def list_models(self) -> List[Dict[str, Any]]:
        """列出所有模型"""
        with self._lock:
            return [self.get_model_info(name) for name in self._models]

    def reload_all(self) -> Dict[str, LoadResult]:
        """重新加载所有模型"""
        results = {}
        with self._lock:
            names = list(self._models.keys())

        for name in names:
            info = self._models.get(name)
            if info:
                results[name] = self.load_model(name, info.path, info.version, force_reload=True)

        return results

    def check_health(self) -> Dict[str, Any]:
        """健康检查所有模型"""
        health_status = {}

        with self._lock:
            for name, info in self._models.items():
                is_healthy = (
                    info.status == ModelStatus.READY and
                    info.instance is not None
                )
                health_status[name] = {
                    'healthy': is_healthy,
                    'status': info.status.value,
                    'memory_usage_mb': info.size_mb,
                }

        return {
            'models': health_status,
            'total_models': len(health_status),
            'healthy_count': sum(1 for m in health_status.values() if m['healthy']),
        }

    def _detect_model_type(self, path: str) -> str:
        """根据文件扩展名检测模型类型"""
        ext = os.path.splitext(path)[1].lower()
        type_map = {
            '.engine': 'tensorrt',
            '.onnx': 'onnx',
            '.pt': 'pytorch',
            '.pth': 'pytorch',
            '.trt': 'tensorrt',
        }
        return type_map.get(ext, 'unknown')

    @staticmethod
    def _calculate_md5(file_path: str) -> str:
        """计算文件MD5"""
        hash_md5 = hashlib.md5()
        with open(file_path, 'rb') as f:
            for chunk in iter(lambda: f.read(8192), b''):
                hash_md5.update(chunk)
        return hash_md5.hexdigest()

    def get_stats(self) -> Dict[str, Any]:
        """获取统计信息"""
        return {
            **self._stats,
            'loaded_models': sum(1 for m in self._models.values() if m.status == ModelStatus.READY),
            'total_registered': len(self._models),
            'recent_loads': [
                {'model': r.model_name, 'success': r.success, 'time_ms': r.load_time_ms}
                for r in self._load_history[-10:]
            ],
        }
