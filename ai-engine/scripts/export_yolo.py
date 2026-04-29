"""
YOLO11模型导出脚本
"""

import argparse
from pathlib import Path
from ultralytics import YOLO


def export_yolo_tensorrt(
    model_path: str,
    output_path: str,
    imgsz: int = 640,
    half: bool = True,
    dynamic: bool = True,
    batch: int = 1,
    workspace: int = 4
):
    """
    导出YOLO模型为TensorRT引擎
    
    Args:
        model_path: YOLO模型路径 (.pt)
        output_path: 输出路径 (.engine)
        imgsz: 输入图像尺寸
        half: 是否使用FP16半精度
        dynamic: 是否动态batch
        batch: 最大batch size
        workspace: 工作空间大小(GB)
    """
    print(f"加载模型: {model_path}")
    model = YOLO(model_path)
    
    print(f"导出TensorRT引擎...")
    print(f"  输入尺寸: {imgsz}x{imgsz}")
    print(f"  FP16: {half}")
    print(f"  动态Batch: {dynamic}")
    print(f"  最大Batch: {batch}")
    print(f"  工作空间: {workspace}GB")
    
    # 导出TensorRT
    model.export(
        format='engine',
        imgsz=imgsz,
        half=half,
        dynamic=dynamic,
        batch=batch,
        workspace=workspace,
        device=0
    )
    
    print(f"模型已导出到: {output_path}")


def main():
    parser = argparse.ArgumentParser(description='Export YOLO model to TensorRT')
    parser.add_argument('--model', type=str, required=True, help='YOLO model path (.pt)')
    parser.add_argument('--output', type=str, required=True, help='Output path (.engine)')
    parser.add_argument('--imgsz', type=int, default=640, help='Input image size')
    parser.add_argument('--half', action='store_true', help='Use FP16')
    parser.add_argument('--dynamic', action='store_true', help='Dynamic batch')
    parser.add_argument('--batch', type=int, default=1, help='Max batch size')
    parser.add_argument('--workspace', type=int, default=4, help='Workspace size (GB)')
    
    args = parser.parse_args()
    
    export_yolo_tensorrt(
        model_path=args.model,
        output_path=args.output,
        imgsz=args.imgsz,
        half=args.half,
        dynamic=args.dynamic,
        batch=args.batch,
        workspace=args.workspace
    )


if __name__ == "__main__":
    main()
