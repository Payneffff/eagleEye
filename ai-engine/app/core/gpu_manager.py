"""
GPU内存管理器

管理CUDA显存分配、显存池、OOM保护
"""

import logging
import threading
import gc
from typing import Optional, Dict, Any, List
from dataclasses import dataclass, field

logger = logging.getLogger(__name__)


@dataclass
class GPUMemoryInfo:
    """GPU内存信息"""
    total_mb: float = 0.0
    used_mb: float = 0.0
    free_mb: float = 0.0
    allocated_mb: float = 0.0
    reserved_mb: float = 0.0
    utilization_percent: float = 0.0


@dataclass
class MemoryPool:
    """内存池"""
    name: str
    max_size_mb: float
    current_size_mb: float = 0.0
    allocations: Dict[str, int] = field(default_factory=dict)

    def allocate(self, key: str, size_mb: float) -> bool:
        if self.current_size_mb + size_mb > self.max_size_mb:
            return False
        self.allocations[key] = int(size_mb)
        self.current_size_mb += size_mb
        return True

    def release(self, key: str) -> bool:
        if key in self.allocations:
            self.current_size_mb -= self.allocations.pop(key)
            return True
        return False


class GPUMemoryManager:
    """
    GPU内存管理器

    功能：
    - 显存使用监控
    - 内存池管理（为不同模型/通道分配独立内存）
    - OOM保护和自动释放
    - 显存碎片整理建议
    """

    def __init__(self, warning_threshold: float = 85.0, critical_threshold: float = 95.0):
        """
        初始化GPU内存管理器

        Args:
            warning_threshold: 警告阈值(%)
            critical_threshold: 危险阈值(%)
        """
        self._warning_threshold = warning_threshold
        self._critical_threshold = critical_threshold
        self._pools: Dict[str, MemoryPool] = {}
        self._lock = threading.Lock()
        self._pynvml_available = False
        self._init_pynvml()

        # 预定义内存池
        self._create_default_pools()

    def _init_pynvml(self):
        """初始化PyNVML"""
        try:
            import pynvml
            pynvml.nvmlInit()
            self._pynvml_handle = pynvml.nvmlDeviceGetHandleByIndex(0)
            self._pynvml_available = True
            logger.info("PyNVML initialized successfully")
        except ImportError:
            logger.warning("PyNVML not available, GPU memory monitoring limited")
            self._pynvml_available = False
        except Exception as e:
            logger.error(f"PyNVML init failed: {e}")
            self._pynvml_available = False

    def _create_default_pools(self):
        """创建默认内存池"""
        # 主检测模型池 (最大4GB)
        self.create_pool('detector', max_size_mb=4096)
        # 分类模型池 (最大2GB)
        self.create_pool('classifier', max_size_mb=2048)
        # 视频帧缓存池 (最大2GB)
        self.create_pool('frame_buffer', max_size_mb=2048)
        # 临时推理缓冲池 (最大1GB)
        self.create_pool('inference_temp', max_size_mb=1024)

    def create_pool(self, name: str, max_size_mb: float) -> MemoryPool:
        """创建内存池"""
        with self._lock:
            pool = MemoryPool(name=name, max_size_mb=max_size_mb)
            self._pools[name] = pool
            logger.info(f"Created memory pool: {name} ({max_size_mb}MB)")
            return pool

    def get_memory_info(self) -> GPUMemoryInfo:
        """
        获取当前GPU内存信息

        Returns:
            GPU内存信息对象
        """
        info = GPUMemoryInfo()

        if not self._pynvml_available:
            return info

        try:
            import pynvml

            mem_info = pynvml.nvmlDeviceMemoryInfo(self._pynvml_handle)
            info.total_mb = mem_info.total / (1024 * 1024)
            info.used_mb = mem_info.used / (1024 * 1024)
            info.free_mb = mem_info.free / (1024 * 1024)
            info.utilization_percent = (info.used_mb / info.total_mb) * 100 if info.total_mb > 0 else 0

            # CUDA分配信息
            try:
                import torch
                if torch.cuda.is_available():
                    info.allocated_mb = torch.cuda.memory_allocated(0) / (1024 * 1024)
                    info.reserved_mb = torch.cuda.memory_reserved(0) / (1024 * 1024)
            except ImportError:
                pass

        except Exception as e:
            logger.error(f"Failed to get GPU memory info: {e}")

        return info

    def allocate_from_pool(self, pool_name: str, key: str, size_mb: float) -> bool:
        """
        从指定内存池分配内存

        Args:
            pool_name: 内存池名称
            key: 分配标识符
            size_mb: 分配大小(MB)

        Returns:
            是否分配成功
        """
        with self._lock:
            pool = self._pools.get(pool_name)
            if not pool:
                logger.warning(f"Pool not found: {pool_name}")
                return False

            success = pool.allocate(key, size_mb)
            if success:
                logger.debug(f"Allocated {size_mb:.1f}MB from pool '{pool_name}' for '{key}'")
            else:
                logger.warning(f"Pool '{pool_name}' full, cannot allocate {size_mb:.1f}MB for '{key}'")

            return success

    def release_from_pool(self, pool_name: str, key: str):
        """从指定内存池释放内存"""
        with self._lock:
            pool = self._pools.get(pool_name)
            if pool and pool.release(key):
                logger.debug(f"Released '{key}' from pool '{pool_name}'")

    def check_health(self) -> Dict[str, Any]:
        """
        健康检查

        Returns:
            包含健康状态和各池信息的字典
        """
        mem_info = self.get_memory_info()
        util = mem_info.utilization_percent

        status = "healthy"
        if util >= self._critical_threshold:
            status = "critical"
        elif util >= self._warning_threshold:
            status = "warning"

        pools_info = {}
        with self._lock:
            for name, pool in self._pools.items():
                usage_pct = (pool.current_size_mb / pool.max_size_mb * 100) if pool.max_size_mb > 0 else 0
                pools_info[name] = {
                    'max_mb': pool.max_size_mb,
                    'used_mb': round(pool.current_size_mb, 1),
                    'usage_percent': round(usage_pct, 1),
                    'allocations': len(pool.allocations),
                }

        return {
            'status': status,
            'gpu_memory': {
                'total_mb': round(mem_info.total_mb, 1),
                'used_mb': round(mem_info.used_mb, 1),
                'free_mb': round(mem_info.free_mb, 1),
                'utilization_percent': round(util, 1),
                'cuda_allocated_mb': round(mem_info.allocated_mb, 1),
                'cuda_reserved_mb': round(mem_info.reserved_mb, 1),
            },
            'pools': pools_info,
            'recommendations': self._get_recommendations(util, mem_info),
        }

    def cleanup(self, aggressive: bool = False):
        """
        清理GPU显存

        Args:
            aggressive: 是否进行激进清理（清空所有CUDA缓存）
        """
        logger.info(f"Starting GPU cleanup (aggressive={aggressive})")

        # 清空所有内存池
        with self._lock:
            for pool in self._pools.values():
                pool.allocations.clear()
                pool.current_size_mb = 0.0

        # Python GC
        gc.collect()

        # CUDA清理
        try:
            import torch
            if torch.cuda.is_available():
                torch.cuda.empty_cache()
                if aggressive:
                    torch.cuda.ipc_collect()
                logger.info("CUDA cache cleared")
        except ImportError:
            pass

        final_mem = self.get_memory_info()
        logger.info(f"Cleanup complete. GPU memory: {final_mem.used_mb:.1f}MB / {final_mem.total_mb:.1f}MB")

    def _get_recommendations(self, util_percent: float, mem_info: GPUMemoryInfo) -> List[str]:
        """获取优化建议"""
        recommendations = []

        if util_percent > self._critical_threshold:
            recommendations.append("CRITICAL: GPU内存接近耗尽，建议立即清理或减少并发流数量")
            recommendations.append("考虑降低输入分辨率或减少batch size")
        elif util_percent > self._warning_threshold:
            recommendations.append(f"WARNING: GPU内存使用率{util_percent:.1f}%，接近警告阈值")

        if mem_info.reserved_mb > mem_info.allocated_mb * 1.5:
            recommendations.append("建议调用cleanup()释放CUDA缓存碎片")

        if util_percent < 30:
            recommendations.append(f"GPU利用率较低({util_percent:.0f}%)，可增加并发处理路数以提升吞吐量")

        return recommendations
