"""
检测结果缓存

缓存检测结果以减少重复推理，支持TTL过期和LRU淘汰
"""

import time
import threading
import hashlib
import logging
from typing import Any, Dict, Optional, List
from collections import OrderedDict

logger = logging.getLogger(__name__)


class DetectionCache:
    """
    检测结果缓存

    特性：
    - 基于帧指纹的key（MD5 of frame data）
    - TTL自动过期
    - LRU淘汰策略
    - 线程安全
    - 缓存命中率统计
    """

    def __init__(self, max_size: int = 1000, default_ttl: float = 2.0):
        """
        初始化缓存

        Args:
            max_size: 最大缓存条目数
            default_ttl: 默认过期时间(秒)
        """
        self._cache: OrderedDict[str, Any] = OrderedDict()
        self._timestamps: Dict[str, float] = {}
        self._max_size = max_size
        self._default_ttl = default_ttl
        self._lock = threading.Lock()

        # 统计
        self._hits = 0
        self._misses = 0
        self._evictions = 0

    def get(self, frame: Any) -> Optional[List[Dict]]:
        """
        获取缓存的检测结果

        Args:
            frame: 图像帧 (numpy array)

        Returns:
            缓存的检测列表，或None(未命中)
        """
        key = self._compute_key(frame)

        with self._lock:
            if key not in self._cache:
                self._misses += 1
                return None

            # 检查是否过期
            if self._is_expired(key):
                del self._cache[key]
                del self._timestamps[key]
                self._misses += 1
                return None

            # LRU: 移到末尾
            self._cache.move_to_end(key)
            self._hits += 1
            return self._cache[key]

    def put(self, frame: Any, detections: List[Dict], ttl: Optional[float] = None):
        """
        存入缓存

        Args:
            frame: 图像帧
            detections: 检测结果列表
            ttl: 过期时间(秒)，使用默认值如果未指定
        """
        key = self._compute_key(frame)
        expire_ttl = ttl or self._default_ttl

        with self._lock:
            # 如果已存在，先删除
            if key in self._cache:
                del self._cache[key]

            # 淘汰最旧的条目
            while len(self._cache) >= self._max_size:
                oldest_key = next(iter(self._cache))
                del self._cache[oldest_key]
                del self._timestamps[oldest_key]
                self._evictions += 1

            # 插入新条目
            self._cache[key] = detections
            self._timestamps[key] = time.time() + expire_ttl

    def invalidate(self, channel_id: Optional[int] = None):
        """
        使缓存失效

        Args:
            channel_id: 指定通道ID则只清除该通道，否则清除全部
        """
        with self._lock:
            if channel_id is None:
                count = len(self._cache)
                self._cache.clear()
                self._timestamps.clear()
                logger.info(f"Cache cleared: {count} entries")
            else:
                # 清除包含该channel_id的条目
                keys_to_remove = [
                    k for k in self._cache.keys()
                    if f'ch{channel_id}' in k
                ]
                for k in keys_to_remove:
                    del self._cache[k]
                    del self._timestamps[k]
                logger.info(f"Cache invalidated for channel {channel_id}: {len(keys_to_remove)} entries")

    def cleanup(self):
        """清理过期条目"""
        with self._lock:
            expired_keys = [k for k in self._timestamps if self._is_expired(k)]
            for k in expired_keys:
                del self._cache[k]
                del self._timestamps[k]

            if expired_keys:
                logger.debug(f"Cleaned up {len(expired_keys)} expired entries")

    def get_stats(self) -> Dict[str, Any]:
        """获取缓存统计"""
        total = self._hits + self._misses
        return {
            'size': len(self._cache),
            'max_size': self._max_size,
            'hits': self._hits,
            'misses': self._misses,
            'hit_rate': round(self._hits / total * 100, 1) if total > 0 else 0,
            'evictions': self._evictions,
            'default_ttl_s': self._default_ttl,
        }

    def _compute_key(self, frame: Any) -> str:
        """计算帧的缓存键（基于采样像素的MD5）"""
        try:
            import numpy as np
            # 对图像进行降采样后计算hash，避免计算全图
            sample = frame[::20, ::20] if frame is not None else b''
            h = hashlib.md5(sample.tobytes()).hexdigest()
            return h
        except Exception:
            return str(id(frame))

    def _is_expired(self, key: str) -> bool:
        """检查是否过期"""
        return time.time() > self._timestamps.get(key, 0)
