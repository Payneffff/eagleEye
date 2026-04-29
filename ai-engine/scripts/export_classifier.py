"""
分类模型导出脚本 - 将PyTorch ResNet50分类模型导出为ONNX格式

支持导出：
- 安全帽检测模型 (helmet_classifier.onnx)
- 反光衣检测模型 (vest_classifier.onnx)

用法:
    python scripts/export_classifier.py
    python scripts/export_classifier.py --checkpoint checkpoints/helmet_best.pth --output models/helmet_classifier.onnx --classes 2
"""

import argparse
import torch
import torch.onnx
from torchvision.models import resnet50, ResNet50_Weights


def export_classifier_onnx(
    checkpoint_path: str,
    output_path: str,
    num_classes: int = 2,
    input_size: int = 224,
    opset_version: int = 12,
):
    """
    导出分类模型为ONNX格式

    Args:
        checkpoint_path: 训练好的模型权重路径 (.pth)
        output_path: 输出的ONNX文件路径
        num_classes: 分类数量 (默认2: 戴/未戴 或 穿/未穿)
        input_size: 输入图像尺寸 (默认224)
        opset_version: ONNX算子集版本
    """
    print(f"正在加载预训练ResNet50...")
    model = resnet50(weights=ResNet50_Weights.IMAGENET1K_V2)

    print(f"修改分类头为 {num_classes} 类...")
    model.fc = torch.nn.Linear(model.fc.in_features, num_classes)

    if checkpoint_path and checkpoint_path != "none":
        print(f"加载训练权重: {checkpoint_path}")
        try:
            checkpoint = torch.load(checkpoint_path, map_location='cpu', weights_only=False)
            if isinstance(checkpoint, dict) and 'model_state_dict' in checkpoint:
                model.load_state_dict(checkpoint['model_state_dict'])
            elif isinstance(checkpoint, dict):
                model.load_state_dict(checkpoint)
            else:
                raise ValueError("不支持的checkpoint格式")
            print("权重加载成功")
        except FileNotFoundError:
            print(f"[WARN] 权重文件不存在: {checkpoint_path}, 使用随机初始化权重")

    model.eval()
    model.to('cpu')

    dummy_input = torch.randn(1, 3, input_size, input_size)

    print(f"导出ONNX到: {output_path}")
    print(f"  - 输入尺寸: ({input_size}, {input_size})")
    print(f"  - 类别数: {num_classes}")
    print(f"  - ONNX opset: {opset_version}")

    torch.onnx.export(
        model,
        dummy_input,
        output_path,
        export_params=True,
        opset_version=opset_version,
        do_constant_folding=True,
        input_names=['input'],
        output_names=['output'],
        dynamic_axes={
            'input': {0: 'batch_size'},
            'output': {0: 'batch_size'},
        },
    )

    import onnx
    onnx_model = onnx.load(output_path)
    onnx.checker.check_model(onnx_model)
    print("ONNX模型验证通过 ✓")


def main():
    parser = argparse.ArgumentParser(description="导出分类模型为ONNX格式")
    parser.add_argument('--checkpoint', type=str, default='none', help='训练权重路径')
    parser.add_argument('--output', type=str, required=True, help='输出ONNX路径')
    parser.add_argument('--classes', type=int, default=2, help='分类数')
    parser.add_argument('--size', type=int, default=224, help='输入尺寸')
    parser.add_argument('--type', choices=['helmet', 'vest'], required=True, help='模型类型')

    args = parser.parse_args()

    if args.type == 'helmet':
        default_output = args.output or 'models/helmet_classifier.onnx'
        default_classes = args.classes or 2
        desc = "安全帽检测"
    else:
        default_output = args.output or 'models/vest_classifier.onnx'
        default_classes = args.classes or 2
        desc = "反光衣检测"

    print(f"\n{'='*50}")
    print(f"EagleEye - {desc}模型ONNX导出")
    print(f"{'='*50}\n")

    export_classifier_onnx(
        checkpoint_path=args.checkpoint,
        output_path=args.output or default_output,
        num_classes=args.classes or default_classes,
        input_size=args.size,
    )

    print(f"\n{desc}模型已成功导出到: {args.output}")


if __name__ == "__main__":
    main()
