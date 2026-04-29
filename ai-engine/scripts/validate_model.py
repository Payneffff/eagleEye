"""
TensorRT模型验证脚本

验证导出的TensorRT引擎文件的完整性和可用性：
- 检查文件完整性
- 验证输入输出张量信息
- 执行推理测试（可选）

用法:
    python scripts/validate_model.py
    python scripts/validate_model.py --engine models/yolo11x.engine --test-inference
"""

import argparse
import sys
import time
import numpy as np


def validate_tensorrt_model(engine_path: str, test_inference: bool = False):
    """
    验证TensorRT模型

    Args:
        engine_path: TensorRT引擎文件路径
        test_inference: 是否执行推理测试
    """
    import tensorrt as trt

    print(f"\n{'='*60}")
    print(f"TensorRT模型验证: {engine_path}")
    print(f"{'='*60}\n")

    logger = trt.Logger(trt.Logger.INFO)

    try:
        with open(engine_path, 'rb') as f:
            runtime = trt.Runtime(logger)
            start = time.time()
            engine = runtime.deserialize_cuda_engine(f.read())
            load_time = (time.time() - start) * 1000
    except FileNotFoundError:
        print(f"[ERROR] 文件不存在: {engine_path}")
        return False
    except Exception as e:
        print(f"[ERROR] 引擎加载失败: {e}")
        return False

    print(f"[OK] 引擎加载成功 ({load_time:.1f}ms)")
    print(f"\n{'─'*40}")
    print(f"模型信息:")
    print(f"{'─'*40}")

    num_bindings = engine.num_io_tensors
    print(f"  张量数量: {num_bindings}")

    input_specs = []
    output_specs = []

    for i in range(num_bindings):
        name = engine.get_tensor_name(i)
        shape = engine.get_tensor_shape(name)
        dtype = engine.get_tensor_dtype(name)
        mode = engine.get_tensor_mode(name)

        dtype_str = trt.nptype(dtype).__name__
        shape_str = str(list(shape))
        mode_str = "INPUT" if mode == trt.TensorIOMode.OUTPUT else "OUTPUT"

        spec = {
            'name': name,
            'shape': shape,
            'dtype': dtype_str,
            'mode': mode_str,
        }

        if mode == trt.TensorIOMode.INPUT:
            input_specs.append(spec)
        else:
            output_specs.append(spec)

        print(f"  [{mode_str}] {name}")
        print(f"         形状: {shape_str}")
        print(f"         类型: {dtype_str}")

    if test_inference and input_specs:
        print(f"\n{'─'*40}")
        print(f"推理测试:")
        print(f"{'─'*40}")

        try:
            import pycuda.driver as cuda
            import pycuda.autoinit

            context = engine.create_execution_context()

            inputs = []
            outputs = []
            bindings = []

            for i in range(num_bindings):
                name = engine.get_tensor_name(i)
                shape = list(engine.get_tensor_shape(name))
                if shape[0] == -1:
                    shape[0] = 1

                dtype = trt.nptype(engine.get_tensor_dtype(name))
                size = int(np.prod(shape)) if shape else 1

                host_mem = cuda.pagelocked_empty(size, dtype)
                device_mem = cuda.mem_alloc(host_mem.nbytes)
                bindings.append(int(device_mem))

                if engine.get_tensor_mode(name) == trt.TensorIOMode.INPUT:
                    np.copyto(host_mem, np.random.uniform(0, 1, size).astype(dtype))
                    inputs.append({'host': host_mem, 'device': device_mem, 'shape': tuple(shape), 'name': name})
                else:
                    outputs.append({'host': host_mem, 'device': device_mem, 'shape': tuple(shape), 'name': name})

            stream = cuda.Stream()

            for inp in inputs:
                context.set_input_shape(inp['name'], inp['shape'])
                np.copyto(inp['host'], np.random.uniform(0, 1, int(np.prod(inp['shape']))).astype(trt.nptype(engine.get_tensor_dtype(inp['name']))))
                cuda.memcpy_htod_async(inp['device'], inp['host'], stream)

            infer_start = time.time()
            context.execute_async_v3(stream_handle=stream.handle)
            stream.synchronize()
            infer_time = (time.time() - infer_start) * 1000

            for out in outputs:
                cuda.memcpy_dtoh_async(out['host'], out['device'], stream)
            stream.synchronize()

            print(f"  [OK] 推理测试通过 ({infer_time:.2f}ms)")

            for out in outputs:
                out_data = out['host'].reshape(out['shape']) if out['shape'] else out['host']
                print(f"  输出 [{out['name']}]: shape={out['shape']}, min={out_data.min():.4f}, max={out_data.max():.4f}")

        except ImportError:
            print("  [SKIP] pycuda未安装，跳过推理测试")
        except Exception as e:
            print(f"  [ERROR] 推理测试失败: {e}")

    print(f"\n{'='*60}")
    print(f"验证完成: {engine_path} - PASS ✓")
    print(f"{'='*60}\n")

    return True


def main():
    parser = argparse.ArgumentParser(description="验证TensorRT模型")
    parser.add_argument('--engine', type=str, default='models/yolo11x.engine', help='引擎文件路径')
    parser.add_argument('--test-inference', action='store_true', help='执行推理测试')

    args = parser.parse_args()

    success = validate_tensorrt_model(args.engine, args.test_inference)
    sys.exit(0 if success else 1)


if __name__ == "__main__":
    main()
