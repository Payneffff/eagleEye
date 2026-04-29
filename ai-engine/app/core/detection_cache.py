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
    - 基于帧指纹的key（MD5 of frame data + channel_id前缀）
    - TTL自动过期
    - LRU淘汰策略
    - 线程安全
    - 缓存命中率统计
    - 支持按通道ID失效
    """

    def __init__(self, max_size: int = 1000, default_ttl: float = 2.0):
        self._cache: OrderedDict[str, Any] = OrderedDict()
        self._timestamps: Dict[str, float] = {}
        self._max_size = max_size
        self._default_ttl = default_ttl
        self._lock = threading.Lock()

        self._hits = 0
        self._misses = 0
        self._evictions = 0

    def get(self, frame: Any, channel_id: int = 0) -> Optional[List[Dict]]:
        key = self._compute_key(frame, channel_id)

        with self._lock:
            if key not in self._cache:
                self._misses += 1
                return None

            if self._is_expired(key):
                del self._cache[key]
                del self._timestamps[key]
                self._misses += 1
                return None

            self._cache.move_to_end(key)
            self._hits += 1
            return self._cache[key]

    def put(self, frame: Any, detections: List[Dict], channel_id: int = 0, ttl: Optional[float] = None):
        key = self._compute_key(frame, channel_id)
        expire_ttl = ttl or self._default_ttl

        with self._lock:
            if key in self._cache:
                del self._cache[key]

            while len(self._cache) >= self._max_size:
                oldest_key = next(iter(self._cache))
                del self._cache[oldest_key]
                del self._timestamps[oldest_key]
                self._evictions += 1

            self._cache[key] = detections
            self._timestamps[key] = time.time() + expire_ttl

    def invalidate(self, channel_id: Optional[int] = None):
        with self._lock:
            if channel_id is None:
                count = len(self._cache)
                self._cache.clear()
                self._timestamps.clear()
                logger.info(f"Cache cleared: {count} entries")
            else:
                prefix = f"ch{channel_id}:"
                keys_to_remove = [k for k in self._cache.keys() if k.startswith(prefix)]
                for k in keys_to_remove:
                    del self._cache[k]
                    del self._timestamps[k]
                logger.info(f"Cache invalidated for channel {channel_id}: {len(keys_to_remove)} entries")

    def cleanup(self):
        with self._lock:
            expired_keys = [k for k in self._timestamps if self._is_expired(k)]
            for k in expired_keys:
                del self._cache[k]
                del self._timestamps[k]

            if expired_keys:
                logger.debug(f"Cleaned up {len(expired_keys)} expired entries")

    def get_stats(self) -> Dict[str, Any]:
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

    def _compute_key(self, frame: Any, channel_id: int = 0) -> str:
        try:
            import numpy as np
            sample = frame[::20, ::20] if frame is not None else b''
            h = hashlib.md5(sample.tobytes()).hexdigest()
            return f"ch{channel_id}:{h}"
        except Exception:
            return f"ch{channel_id}:{id(frame)}"

    def _is_expired(self, key: str) -> bool:
        return time.time() > self._timestamps.get(key, 0)
