"""
图像预处理工具集

统一的图像预处理管道，用于AI推理前的标准化处理
"""

import cv2
import numpy as np
from typing import Tuple, Optional, List


def resize_with_pad(
    image: np.ndarray,
    target_size: Tuple[int, int],
    color: Tuple[int, int, int] = (114, 114, 114),
    interpolation: int = cv2.INTER_LINEAR,
) -> Tuple[np.ndarray, float, Tuple[float, float]]:
    """
    等比例缩放并填充（保持宽高比）

    Args:
        image: 输入图像(BGR)
        target_size: 目标尺寸 (width, height)
        color: 填充颜色 (B, G, R)
        interpolation: 插值方法

    Returns:
        (处理后的图像, 缩放比例, 填充偏移量)
    """
    h, w = image.shape[:2]
    tw, th = target_size

    scale = min(tw / w, th / h)
    nw, nh = int(w * scale), int(h * scale)

    resized = cv2.resize(image, (nw, nh), interpolation=interpolation)

    pad_w = tw - nw
    pad_h = th - nh
    pad_top = pad_h // 2
    pad_bottom = pad_h - pad_top
    pad_left = pad_w // 2
    pad_right = pad_w - pad_left

    padded = cv2.copyMakeBorder(
        resized,
        pad_top, pad_bottom, pad_left, pad_right,
        cv2.BORDER_CONSTANT,
        value=color,
    )

    return padded, scale, (pad_left / tw, pad_top / th)


def letterbox_resize(
    image: np.ndarray,
    new_shape: Tuple[int, int] = (640, 640),
    color: Tuple[int, int, int] = (114, 114, 114),
    auto: bool = False,
    scaleup: bool = False,
) -> Tuple[np.ndarray, float, Tuple[float, float], Tuple[int, int]]:
    """
    Letterbox缩放 + 填充（YOLO系列标准预处理）

    Args:
        image: 输入图像
        new_shape: 目标尺寸
        color: 填充颜色
        auto: 自动选择较小的缩放维度
        scaleup: 是否允许放大

    Returns:
        (处理后图像, 缩放比例, 填充偏移, 原始尺寸)
    """
    shape = image.shape[:2]
    r = min(new_shape[0] / shape[0], new_shape[1] / shape[1])

    if not scaleup:
        r = min(r, 1.0)

    ratio = r, r
    new_unpad = int(round(shape[1] * r)), int(round(shape[0] * r))
    dw, dh = new_shape[1] - new_unpad[0], new_shape[0] - new_unpad[1]

    dw /= 2
    dh /= 2

    if shape[1] != shape[0]:
        dw, dh = np.mod(dw, 32), np.mod(dh, 32)

    top, bottom = int(round(dh - 0.1)), int(round(dh + 0.1))
    left, right = int(round(dw - 0.1)), int(round(dw + 0.1))

    padded = cv2.copyMakeBorder(image, top, bottom, left, right, cv2.BORDER_CONSTANT, value=color)
    return padded, r, (left, top), shape


def normalize_image(
    image: np.ndarray,
    mean: Optional[List[float]] = None,
    std: Optional[List[float]] = None,
) -> np.ndarray:
    """
    图像归一化

    Args:
        image: 输入图像 (0-255 uint8 或 0-1 float32)
        mean: 各通道均值
        std: 各通道标准差

    Returns:
        归一化后的图像 (float32)
    """
    img = image.astype(np.float32)

    if image.max() > 1.0:
        img /= 255.0

    if mean is not None:
        mean_arr = np.array(mean, dtype=np.float32).reshape(1, 1, -1)
        img -= mean_arr

    if std is not None:
        std_arr = np.array(std, dtype=np.float32).reshape(1, 1, -1)
        img /= std_arr

    return img


def to_tensor(
    image: np.ndarray,
    channel_first: bool = True,
) -> np.ndarray:
    """将HWC numpy数组转换为模型输入tensor格式"""
    tensor = np.ascontiguousarray(image.transpose((2, 0, 1)) if channel_first else image)
    return tensor.astype(np.float32)


def crop_roi(
    image: np.ndarray,
    bbox: List[float],
    padding: float = 0.0,
) -> np.ndarray:
    """
    裁剪ROI区域

    Args:
        image: 输入图像
        bbox: [x1, y1, x2, y2] (相对坐标 0-1 或绝对像素坐标)
        padding: 扩展比例

    Returns:
        ROI区域图像
    """
    h, w = image.shape[:2]
    x1, y1, x2, y2 = bbox

    # 如果是相对坐标，转换为绝对坐标
    if max(x1, y1, x2, y2) <= 1.0:
        x1, y1, x2, y2 = int(x1 * w), int(y1 * h), int(x2 * w), int(y2 * h)

    # 添加padding
    pw = int((x2 - x1) * padding)
    ph = int((y2 - y1) * padding)
    x1 = max(0, x1 - pw)
    y1 = max(0, y1 - ph)
    x2 = min(w, x2 + pw)
    y2 = min(h, y2 + ph)

    return image[y1:y2, x1:x2]


def enhance_image(
    image: np.ndarray,
    brightness: float = 0.0,
    contrast: float = 1.0,
    sharpness: float = 1.0,
) -> np.ndarray:
    """
    图像增强

    Args:
        image: 输入图像
       亮度调整 (-1 到 1)
        对比度调整 (0+)
        锐度调整 (0+)
    """
    result = image.astype(np.float32)

    if brightness != 0:
        result += brightness * 127.5

    if contrast != 1.0:
        factor = (259 * (contrast + 255)) / (255 * (259 - contrast))
        result = factor * (result - 128) + 128

    if sharpness != 1.0:
        blurred = cv2.GaussianBlur(result, (0, 0), sigmaX=3)
        result = cv2.addWeighted(result, sharpness, blurred, 1 - sharpness, 0)

    return np.clip(result, 0, 255).astype(np.uint8)
