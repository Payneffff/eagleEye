"""
批处理器 - 动态批量推理优化

将多个独立的推理请求合并为批次处理，提升GPU利用率2-4倍。
核心机制：
- 时间窗口内收集请求
- 动态调整批次大小
- 异步结果返回
- 超时自动触发
"""

import asyncio
import uuid
import time
from typing import List, Callable, Any, Optional, Dict
from dataclasses import dataclass, field
from enum import Enum


class BatchState(Enum):
    IDLE = "idle"
    COLLECTING = "collecting"
    PROCESSING = "processing"
    ERROR = "error"


@dataclass
class BatchItem:
    """批处理项"""
    request_id: str
    data: Any
    submit_time: float = field(default_factory=time.time)
    result: Any = None
    error: Optional[Exception] = None
    completed: bool = False


@dataclass
class BatchResult:
    """批处理结果"""
    results: List[Any]
    batch_size: int
    process_time_ms: float
    wait_time_ms: float


@dataclass
class BatchProcessorConfig:
    """批处理器配置"""
    max_batch_size: int = 8
    max_wait_ms: float = 10.0
    min_batch_size: int = 1
    timeout_ms: float = 5000.0


class BatchProcessor:
    """
    动态批处理器

    使用异步队列收集推理请求，在时间窗口或数量达到阈值时
    触发批量推理，显著提升GPU吞吐量。

    Usage:
        processor = BatchProcessor(process_fn=my_inference_fn, max_batch_size=8)
        await processor.start()
        result = await processor.submit(image_data)
        await processor.stop()
    """

    def __init__(
        self,
        process_fn: Callable[[List[Any]], Any],
        config: Optional[BatchProcessorConfig] = None,
    ):
        self.process_fn = process_fn
        self.config = config or BatchProcessorConfig()

        self.queue: asyncio.Queue = asyncio.Queue()
        self.results: Dict[str, BatchItem] = {}
        self._batch_task: Optional[asyncio.Task] = None
        self._state = BatchState.IDLE
        self._running = False

        self._stats = {
            'total_submitted': 0,
            'total_batches': 0,
            'total_processed': 0,
            'avg_batch_size': 0,
            'avg_wait_ms': 0,
            'avg_process_ms': 0,
        }

    @property
    def state(self) -> BatchState:
        return self._state

    @property
    def is_running(self) -> bool:
        return self._running

    async def start(self):
        """启动批处理循环"""
        if self._running:
            return
        self._running = True
        self._state = BatchState.COLLECTING
        self._batch_task = asyncio.create_task(self._batch_loop())

    async def stop(self):
        """停止批处理器"""
        self._running = False
        self._state = BatchState.IDLE
        if self._batch_task:
            self._batch_task.cancel()
            try:
                await self._batch_task
            except asyncio.CancelledError:
                pass

    async def submit(self, item: Any) -> Any:
        """
        提交待处理项目

        Args:
            item: 待处理的数据（如图像）

        Returns:
            处理结果

        Raises:
            Exception: 处理过程中的异常
        """
        request_id = str(uuid.uuid4())
        batch_item = BatchItem(request_id=request_id, data=item)

        self._stats['total_submitted'] += 1
        await self.queue.put(batch_item)

        deadline = time.time() + self.config.timeout_ms / 1000.0
        while time.time() < deadline:
            if request_id in self.results:
                result_item = self.results.pop(request_id)
                if result_item.error:
                    raise result_item.error
                return result_item.result
            await asyncio.sleep(0.001)

        self.results.pop(request_id, None)
        raise TimeoutError(f"Batch processing timeout for request {request_id}")

    async def _batch_loop(self):
        """批处理主循环"""
        while self._running:
            try:
                batch = []
                request_ids = []
                start_time = asyncio.get_event_loop().time()

                while len(batch) < self.config.max_batch_size:
                    elapsed = (asyncio.get_event_loop().time() - start_time) * 1000
                    timeout = max(0, (self.config.max_wait_ms - elapsed) / 1000.0)

                    try:
                        item: BatchItem = await asyncio.wait_for(
                            self.queue.get(), timeout=timeout
                        )
                        batch.append(item)
                        request_ids.append(item.request_id)
                    except asyncio.TimeoutError:
                        break

                if batch:
                    await self._process_batch(batch, request_ids)

            except asyncio.CancelledError:
                break
            except Exception as e:
                self._state = BatchState.ERROR

    async def _process_batch(self, batch: List[BatchItem], request_ids: List[str]):
        """执行批处理"""
        self._state = BatchState.PROCESSING
        process_start = time.time()

        try:
            items_data = [item.data for item in batch]
            results = await self._safe_process(items_data)

            process_time = (time.time() - process_start) * 1000

            for req_id, result in zip(request_ids, results):
                if req_id in self.results:
                    self.results[req_id].result = result
                    self.results[req_id].completed = True
                else:
                    bi = next((b for b in batch if b.request_id == req_id), None)
                    if bi:
                        bi.result = result
                        bi.completed = True
                        self.results[req_id] = bi

            self._update_stats(len(batch), process_time, batch[0].submit_time if batch else 0)

        except Exception as e:
            for req_id in request_ids:
                if req_id in self.results:
                    self.results[req_id].error = e
                else:
                    bi = next((b for b in batch if b.request_id == req_id), None)
                    if bi:
                        bi.error = e
                        self.results[req_id] = bi
        finally:
            self._state = BatchState.COLLECTING

    async def _safe_process(self, items: List[Any]) -> List[Any]:
        """安全执行处理函数（支持同步/异步）"""
        result = self.process_fn(items)
        if asyncio.iscoroutine(result):
            return await result
        return result

    def _update_stats(self, batch_size: int, process_ms: float, first_submit_time: float):
        """更新统计数据"""
        s = self._stats
        s['total_batches'] += 1
        s['total_processed'] += batch_size
        n = s['total_batches']
        s['avg_batch_size'] = (s['avg_batch_size'] * (n - 1) + batch_size) / n
        wait_ms = (time.time() - first_submit_time) * 1000
        s['avg_wait_ms'] = (s['avg_wait_ms'] * (n - 1) + wait_ms) / n
        s['avg_process_ms'] = (s['avg_process_ms'] * (n - 1) + process_ms) / n

    def get_stats(self) -> Dict[str, Any]:
        """获取统计信息"""
        return {
            **self._stats,
            'state': self._state.value,
            'queue_size': self.queue.qsize(),
            'pending_results': len(self.results),
        }

    def reset_stats(self):
        """重置统计"""
        self._stats = {k: 0 for k in self._stats}
