#!/usr/bin/env python3
"""
EagleEye AI 模型准备脚本

功能：
1. 下载 YOLO11 基础模型
2. 导出为 TensorRT 引擎 (.engine)
3. 导出为 ONNX 格式 (.onnx)
4. 设定安全帽/反光衣分类器
5. 建立模型目录结构
6. 验证模型可用性

使用方法:
    python scripts/prepare_models.py              # 下载所有模型
    python scripts/prepare_models.py --yolo-only  # 仅下载YOLO
    python scripts/prepare_models.py --classifiers # 仅下载分类器
    python scripts/prepare_models.py --validate    # 仅验证已有模型

环境要求:
    pip install ultralytics onnx onnxruntime
    TensorRT 需配合 CUDA 环境安装
"""

import os
import sys
import argparse
import shutil
from pathlib import Path

PROJECT_ROOT = Path(__file__).resolve().parent.parent
MODELS_DIR = PROJECT_ROOT / "models"
CONFIG_PATH = PROJECT_ROOT / "config" / "model_config.yaml"

YOLO_MODELS = {
    "yolo11n": {
        "task": "detect",
        "name": "yolo11n",
        "size": "n",
        "description": "YOLO11 Nano - 最快，适合边缘设备",
    },
    "yolo11s": {
        "task": "detect",
        "name": "yolo11s",
        "size": "s",
        "description": "YOLO11 Small - 均衡推荐",
    },
    "yolo11m": {
        "task": "detect",
        "name": "yolo11m",
        "size": "m",
        "description": "YOLO11 Medium - 高精度",
    },
}


def setup_directories():
    dirs = [
        MODELS_DIR / "det",
        MODELS_DIR / "det" / "tensorrt",
        MODELS_DIR / "det" / "onnx",
        MODELS_DIR / "cls" / "helmet",
        MODELS_DIR / "cls" / "helmet" / "tensorrt",
        MODELS_DIR / "cls" / "helmet" / "onnx",
        MODELS_DIR / "cls" / "vest",
        MODELS_DIR / "cls" / "vest" / "tensorrt",
        MODELS_DIR / "cls" / "vest" / "onnx",
    ]
    for d in dirs:
        d.mkdir(parents=True, exist_ok=True)
    print(f"[OK] 模型目录结构已创建: {MODELS_DIR}")


def check_dependency(package, import_name=None):
    if import_name is None:
        import_name = package
    try:
        __import__(import_name)
        return True
    except ImportError:
        return False


def install_dependencies():
    deps = [
        ("ultralytics", "ultralytics"),
        ("onnx", "onnx"),
        ("onnxruntime", "onnxruntime"),
        ("opencv-python", "cv2"),
    ]
    missing = [name for name, imp in deps if not check_dependency(name, imp)]

    if missing:
        print(f"[!] 缺少依赖: {', '.join(missing)}")
        print("[→] 正在安装...")
        import subprocess

        for dep in missing:
            subprocess.check_call([sys.executable, "-m", "pip", "install", dep, "-q"])
        print("[OK] 依赖安装完成")


def download_yolo(model_name="yolo11s", export_onnx=True, export_trt=True):
    try:
        from ultralytics import YOLO
    except ImportError:
        print("[ERROR] 请安装 ultralytics: pip install ultralytics")
        return False

    print(f"\n{'='*50}")
    print(f"[→] 处理 YOLO 模型: {model_name}")
    print(f"{'='*50}")

    det_dir = MODELS_DIR / "det"

    pt_path = det_dir / f"{model_name}.pt"
    onnx_path = det_dir / "onnx" / f"{model_name}.onnx"
    trt_path = det_dir / "tensorrt" / f"{model_name}.engine"

    print(f"[→] 下载基础模型 {model_name}.pt ...")
    model = YOLO(f"{model_name}.pt")
    shutil.move(f"{model_name}.pt", pt_path)
    print(f"[OK] 已保存: {pt_path}")

    if export_onnx:
        print(f"[→] 导出 ONNX 格式...")
        try:
            model.export(format="onnx", imgsz=640, half=True, simplify=True)
            generated = Path(f"{model_name}.onnx")
            if generated.exists():
                shutil.move(str(generated), onnx_path)
                print(f"[OK] ONNX 已保存: {onnx_path}")
            else:
                print("[WARN] ONNX 导出未生成文件，尝试备用方式")
                export_onnx_alt(model, model_name, onnx_path)
        except Exception as e:
            print(f"[WARN] 标准ONNX导出失败: {e}")
            export_onnx_alt(model, model_name, onnx_path)

    if export_trt:
        print(f"[→] 导出 TensorRT 引擎...")
        try:
            model.export(
                format="engine",
                imgsz=640,
                half=True,
                workspace=4,
                device=0,
            )
            generated = Path(f"{model_name}.engine")
            if generated.exists():
                shutil.move(str(generated), trt_path)
                print(f"[OK] TensorRT 已保存: {trt_path}")
            else:
                print("[WARN] TensorRT 导出未生成文件，可能需要 GPU 环境")
        except Exception as e:
            print(f"[WARN] TensorRT 导出失败 (可能需要 NVIDIA GPU): {e}")
            print("[INFO] ONNX 模型可在 CPU 上通过 ONNX Runtime 运行")

    return True


def export_onnx_alt(model, model_name, output_path):
    import torch

    model.model.eval()
    dummy_input = torch.randn(1, 3, 640, 640)
    if hasattr(model.model, "model"):
        m = model.model.model
    else:
        m = model.model

    try:
        torch.onnx.export(
            m,
            dummy_input,
            str(output_path),
            input_names=["images"],
            output_names=["output0"],
            dynamic_axes={"images": {0: "batch"}, "output0": {0: "batch"}},
            opset_version=12,
        )
        print(f"[OK] ONNX 已保存 (备用方式): {output_path}")
    except Exception as e:
        print(f"[WARN] 备用ONNX导出也失败: {e}")


def prepare_classifier(classifier_type):
    print(f"\n{'='*50}")
    print(f"[→] 准备 {classifier_type} 分类器模型")
    print(f"{'='*50}")

    cls_dir = MODELS_DIR / "cls" / classifier_type
    onnx_dir = cls_dir / "onnx"

    if classifier_type == "helmet":
        print("[INFO] 安全帽分类器: 基于 MobileNetV3-Small")
        print("[INFO] 类别: 0-有安全帽, 1-无安全帽")
        model_code = "mobilenet_v3_small"
    else:
        print("[INFO] 反光衣分类器: 基于 MobileNetV3-Small")
        print("[INFO] 类别: 0-有反光衣, 1-无反光衣")
        model_code = "mobilenet_v3_small"

    create_sample_onnx_classifier(onnx_dir, classifier_type)

    print(f"[→] 准备训练脚本模板...")
    train_script = cls_dir / "train.py"
    train_template = f'''
import torch
import torch.nn as nn
from torchvision import models, transforms
from torch.utils.data import DataLoader
import os

NUM_CLASSES = 2
MODEL_NAME = "{model_code}"
DATA_DIR = "data/{classifier_type}"

def create_model():
    if "mobilenet" in MODEL_NAME:
        model = models.mobilenet_v3_small(pretrained=True)
        model.classifier[3] = nn.Linear(model.classifier[3].in_features, NUM_CLASSES)
    else:
        model = models.resnet18(pretrained=True)
        model.fc = nn.Linear(model.fc.in_features, NUM_CLASSES)
    return model

def train():
    device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
    model = create_model().to(device)

    transform = transforms.Compose([
        transforms.Resize((224, 224)),
        transforms.ToTensor(),
        transforms.Normalize([0.485, 0.456, 0.406], [0.229, 0.224, 0.225]),
    ])

    print("训练脚本已生成，请准备数据后运行")
    print(f"数据目录: {{DATA_DIR}}/")
    print("目录结构: train/0/, train/1/, val/0/, val/1/")

if __name__ == "__main__":
    train()
'''
    train_script.write_text(train_template.strip())
    print(f"[OK] 训练脚本模板: {train_script}")

    print(f"\n[INFO] {classifier_type}分类器说明:")
    print(f"  1. 分类器需要针对实际场景训练的模型")
    print(f"  2. 项目内置了示例 ONNX 模型用于接口测试")
    print(f"  3. 生产环境请使用实际数据训练的模型替换")


def create_sample_onnx_classifier(onnx_dir, classifier_type):
    import torch
    import torch.nn as nn

    class SimpleClassifier(nn.Module):
        def __init__(self, num_classes=2):
            super().__init__()
            self.features = nn.Sequential(
                nn.Conv2d(3, 16, 3, 2, 1),
                nn.ReLU(),
                nn.MaxPool2d(2),
                nn.Conv2d(16, 32, 3, 2, 1),
                nn.ReLU(),
                nn.AdaptiveAvgPool2d((1, 1)),
            )
            self.classifier = nn.Linear(32, num_classes)

        def forward(self, x):
            x = self.features(x)
            x = x.view(x.size(0), -1)
            return self.classifier(x)

    model = SimpleClassifier()
    model.eval()
    dummy = torch.randn(1, 3, 224, 224)

    onnx_path = onnx_dir / f"{classifier_type}_classifier.onnx"
    torch.onnx.export(
        model,
        dummy,
        str(onnx_path),
        input_names=["input"],
        output_names=["output"],
        dynamic_axes={"input": {0: "batch"}, "output": {0: "batch"}},
        opset_version=12,
    )
    print(f"[OK] 示例 ONNX 模型: {onnx_path}")


def validate_models():
    print(f"\n{'='*50}")
    print("[→] 验证模型文件完整性")
    print(f"{'='*50}")

    det_dir = MODELS_DIR / "det"
    expected = {
        "YOLO PT 模型": det_dir / "yolo11s.pt",
        "YOLO ONNX": det_dir / "onnx" / "yolo11s.onnx",
        "YOLO TensorRT": det_dir / "tensorrt" / "yolo11s.engine",
        "头盔分类器 ONNX": MODELS_DIR / "cls" / "helmet" / "onnx" / "helmet_classifier.onnx",
        "反光衣分类器 ONNX": MODELS_DIR / "cls" / "vest" / "onnx" / "vest_classifier.onnx",
    }

    all_ok = True
    for name, path in expected.items():
        if path.exists():
            size_mb = path.stat().st_size / (1024 * 1024)
            print(f"  [OK] {name}: {path.name} ({size_mb:.1f} MB)")
        else:
            print(f"  [MISS] {name}: {path.name}")
            all_ok = False

    if all_ok:
        print("\n[OK] 所有模型文件完整!")
    else:
        print("\n[!] 部分模型缺失，运行 python scripts/prepare_models.py 准备")

    return all_ok


def update_config():
    print(f"\n[→] 更新模型配置文件: {CONFIG_PATH}")

    config_content = f"""# EagleEye AI Model Configuration
# 由 scripts/prepare_models.py 自动生成

models:
  detector:
    name: yolo11s
    pt_path: models/det/yolo11s.pt
    onnx_path: models/det/onnx/yolo11s.onnx
    engine_path: models/det/tensorrt/yolo11s.engine
    img_size: 640
    confidence: 0.5
    iou_threshold: 0.45

  helmet_classifier:
    name: helmet_classifier
    onnx_path: models/cls/helmet/onnx/helmet_classifier.onnx
    img_size: 224
    num_classes: 2
    labels:
      0: has_helmet
      1: no_helmet

  vest_classifier:
    name: vest_classifier
    onnx_path: models/cls/vest/onnx/vest_classifier.onnx
    img_size: 224
    num_classes: 2
    labels:
      0: has_vest
      1: no_vest

  tracker:
    algorithm: bytetrack
    max_age: 30
    min_hits: 3

inference:
  batch_size: 4
  num_workers: 2
  device: cuda
  half_precision: true

alert:
  suppress_interval: 60
  min_confidence: 0.6

stream:
  rtsp_buffer_size: 1024
  reconnect_interval: 5
"""
    CONFIG_PATH.write_text(config_content.strip())
    print(f"[OK] 配置已更新: {CONFIG_PATH}")


def main():
    parser = argparse.ArgumentParser(description="EagleEye AI 模型准备工具")
    parser.add_argument(
        "--model",
        default="yolo11s",
        choices=["yolo11n", "yolo11s", "yolo11m"],
        help="YOLO 模型尺寸 (默认: yolo11s)",
    )
    parser.add_argument(
        "--yolo-only",
        action="store_true",
        help="仅下载 YOLO 模型",
    )
    parser.add_argument(
        "--classifiers",
        action="store_true",
        help="仅准备分类器模型",
    )
    parser.add_argument(
        "--validate",
        action="store_true",
        help="仅验证已有模型",
    )
    parser.add_argument(
        "--no-tensorrt",
        action="store_true",
        help="跳过 TensorRT 导出 (无 GPU 环境)",
    )
    parser.add_argument(
        "--no-onnx",
        action="store_true",
        help="跳过 ONNX 导出",
    )

    args = parser.parse_args()

    print("╔══════════════════════════════════════════════╗")
    print("║   EagleEye AI 模型准备工具                   ║")
    print("╚══════════════════════════════════════════════╝")

    if args.validate:
        if validate_models():
            print("\n[OK] 模型检验通过！AI引擎可以启动")
        else:
            print("\n[→] 运行 python scripts/prepare_models.py 准备模型")
        return

    install_dependencies()
    setup_directories()

    if not args.classifiers:
        download_yolo(
            model_name=args.model,
            export_onnx=not args.no_onnx,
            export_trt=not args.no_tensorrt,
        )

    if not args.yolo_only:
        prepare_classifier("helmet")
        prepare_classifier("vest")

    update_config()

    print(f"\n{'='*50}")
    print("模型准备完成!")

    if validate_models():
        print("AI引擎可以启动了:")
        print("  cd ai-engine && bash start.sh")
        print("  python -m app.main")


if __name__ == "__main__":
    main()
