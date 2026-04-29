"""
AI引擎性能基准测试

测试项目：
- 单帧推理延迟
- 批量推理吞吐量
- GPU利用率
- 显存占用
- 模型加载时间

用法:
    python scripts/benchmark.py
    python scripts/benchmark.py --iterations 1000 --warmup 20
"""

import argparse
import time
import sys
import os
import statistics

sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..'))


def generate_test_image(height: int = 1080, width: int = 1920) -> 'numpy.ndarray':
    """生成随机测试图像"""
    import numpy as np
    return np.random.randint(0, 255, (height, width, 3), dtype=np.uint8)


def benchmark_detector(
    engine_path: str = "models/yolo11x.engine",
    iterations: int = 1000,
    warmup: int = 10,
    image_size: tuple = (1080, 1920),
):
    """
    基准测试检测器性能

    Args:
        engine_path: TensorRT引擎路径
        iterations: 测试迭代次数
        warmup: 预热次数
        image_size: 测试图像尺寸 (高, 宽)
    """
    import numpy as np

    print(f"\n{'='*60}")
    print(f"EagleEye AI Engine - 性能基准测试")
    print(f"{'='*60}")
    print(f"\n[配置]")
    print(f"  引擎文件: {engine_path}")
    print(f"  图像尺寸: {image_size[1]}x{image_size[0]}")
    print(f"  迭代次数: {iterations}")
    print(f"  预热次数: {warmup}")

    try:
        from app.core.detector import TensorRTDetector

        load_start = time.time()
        detector = TensorRTDetector(engine_path)
        load_time = (time.time() - load_start) * 1000
        print(f"\n[模型加载] {load_time:.1f}ms")

    except FileNotFoundError:
        print(f"\n[SKIP] 引擎文件不存在: {engine_path}")
        print("请先运行 scripts/export_yolo.py 导出模型")
        return None
    except Exception as e:
        print(f"\n[ERROR] 加载失败: {e}")
        return None

    test_image = generate_test_image(*image_size)

    print(f"\n[预热] 执行 {warmup} 次预热推理...")
    for i in range(warmup):
        detector.detect(test_image, 0.5, 0.45)
        if (i + 1) % 5 == 0:
            print(f"  预热进度: {i+1}/{warmup}")

    print(f"\n[基准测试] 执行 {iterations} 次推理...")
    latencies = []
    detection_counts = []

    total_start = time.time()
    for i in range(iterations):
        iter_start = time.perf_counter()
        results = detector.detect(test_image, 0.5, 0.45)
        iter_end = time.perf_counter()

        latency_ms = (iter_end - iter_start) * 1000
        latencies.append(latency_ms)
        detection_counts.append(len(results))

        if (i + 1) % 100 == 0:
            avg_so_far = statistics.mean(latencies[-100:])
            print(f"  进度: {i+1}/{iterations} | 最近100次平均: {avg_so_far:.2f}ms")

    total_time = time.time() - total_start

    sorted_latencies = sorted(latencies)
    p50 = sorted_latencies[int(len(sorted_latencies) * 0.50)]
    p95 = sorted_latencies[int(len(sorted_latencies) * 0.95)]
    p99 = sorted_latencies[int(len(sorted_latencies) * 0.99)]

    fps = iterations / total_time
    avg_latency = statistics.mean(latencies)
    std_latency = statistics.stdev(latencies) if len(latencies) > 1 else 0
    min_latency = min(latencies)
    max_latency = max(latencies)
    avg_detections = statistics.mean(detection_counts)

    print(f"\n{'='*60}")
    print(f"[结果汇总]")
    print(f"{'='*60}")
    print(f"  总耗时:       {total_time:.2f}s")
    print(f"  吞吐量:       {fps:.2f} FPS")
    print(f"  平均延迟:     {avg_latency:.2f}ms")
    print(f"  标准差:       {std_latency:.2f}ms")
    print(f"  最小延迟:     {min_latency:.2f}ms")
    print(f"  最大延迟:     {max_latency:.2f}ms")
    print(f"  P50 延迟:     {p50:.2f}ms")
    print(f"  P95 延迟:     {p95:.2f}ms")
    print(f"  P99 延迟:     {p99:.2f}ms")
    print(f"  平均检测数:   {avg_detections:.1f}/帧")
    print(f"{'='*60}")

    results = {
        'engine': engine_path,
        'image_size': image_size,
        'iterations': iterations,
        'total_time_s': round(total_time, 2),
        'fps': round(fps, 2),
        'avg_latency_ms': round(avg_latency, 2),
        'std_latency_ms': round(std_latency, 2),
        'min_latency_ms': round(min_latency, 2),
        'max_latency_ms': round(max_latency, 2),
        'p50_ms': round(p50, 2),
        'p95_ms': round(p95, 2),
        'p99_ms': round(p99, 2),
        'load_time_ms': round(load_time, 1),
        'avg_detections': round(avg_detections, 1),
    }

    passed = p99 < 50 and avg_latency < 30
    status = "PASS ✓" if passed else "FAIL ✗"
    print(f"\n[状态] {status} (目标: P99<50ms, 平均<30ms)")

    return results


def benchmark_gpu():
    """GPU信息采集"""
    print(f"\n[GPU信息]")

    try:
        import torch
        if torch.cuda.is_available():
            device_name = torch.cuda.get_device_name(0)
            memory_total = torch.cuda.get_device_properties(0).total_mem / (1024**3)
            memory_allocated = torch.cuda.memory_allocated(0) / (1024**3)
            memory_reserved = torch.cuda.memory_reserved(0) / (1024**3)
            print(f"  设备:   {device_name}")
            print(f"  显存总量: {memory_total:.1f} GB")
            print(f"  已分配:  {memory_allocated:.2f} GB")
            print(f"  已缓存:  {memory_reserved:.2f} GB")
            return {
                'available': True,
                'device_name': device_name,
                'memory_total_gb': round(memory_total, 2),
                'memory_allocated_gb': round(memory_allocated, 3),
                'memory_reserved_gb': round(memory_reserved, 3),
            }
        else:
            print("  CUDA不可用")
            return {'available': False}
    except ImportError:
        print("  PyTorch未安装")
        return {'available': False}


def main():
    parser = argparse.ArgumentParser(description="EagleEye AI Engine 性能基准测试")
    parser.add_argument('--engine', type=str, default='models/yolo11x.engine', help='TensorRT引擎路径')
    parser.add_argument('--iterations', type=int, default=1000, help='迭代次数')
    parser.add_argument('--warmup', type=int, default=10, help='预热次数')
    parser.add_argument('--height', type=int, default=1080, help='图像高度')
    parser.add_argument('--width', type=int, default=1920, help='图像宽度')
    parser.add_argument('--gpu-only', action='store_true', help='仅显示GPU信息')

    args = parser.parse_args()

    gpu_info = benchmark_gpu()

    if not args.gpu_only:
        results = benchmark_detector(
            engine_path=args.engine,
            iterations=args.iterations,
            warmup=args.warmup,
            image_size=(args.height, args.width),
        )

        if results and gpu_info.get('available'):
            results['gpu'] = gpu_info


if __name__ == "__main__":
    main()
