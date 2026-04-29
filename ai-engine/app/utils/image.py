"""
图像处理工具函数
"""

import cv2
import numpy as np
from typing import Optional


def decode_base64_image(base64_str: str) -> np.ndarray:
    """Base64字符串解码为BGR图像"""
    import base64
    img_bytes = base64.b64decode(base64_str)
    arr = np.frombuffer(img_bytes, np.uint8)
    return cv2.imdecode(arr, cv2.IMREAD_COLOR)


def encode_base64_image(image: np.ndarray, quality: int = 85) -> str:
    """图像编码为Base64字符串"""
    import base64
    _, buffer = cv2.imencode('.jpg', image, [cv2.IMWRITE_JPEG_QUALITY, quality])
    return base64.b64encode(buffer).decode('utf-8')


def draw_detections(
    image: np.ndarray,
    detections: list,
    class_names: Optional[dict] = None,
    line_thickness: int = 2,
) -> np.ndarray:
    """
    在图像上绘制检测框和标签

    Args:
        image: BGR图像
        detections: 检测结果列表 [{'bbox': [x1,y1,x2,y2], 'class_id': int, 'class_name': str, 'confidence': float}]
        class_names: 类别名称映射 {id: name}
        line_thickness: 线条粗细

    Returns:
        绘制后的图像
    """
    result = image.copy()
    colors = [
        (255, 0, 0), (0, 165, 255), (0, 255, 0),
        (255, 255, 0), (128, 0, 128), (0, 128, 255),
        (255, 128, 0), (0, 255, 255),
    ]

    for det in detections:
        bbox = det.get('bbox', [])
        if len(bbox) != 4:
            continue

        x1, y1, x2, y2 = map(int, bbox)
        cls_id = det.get('class_id', 0)
        conf = det.get('confidence', 0)

        color = colors[cls_id % len(colors)]
        label = f"{det.get('class_name', '')} {conf:.0%}"

        # 绘制矩形
        cv2.rectangle(result, (x1, y1), (x2, y2), color, line_thickness)

        # 绘制标签背景
        (tw, th), _ = cv2.getTextSize(label, cv2.FONT_HERSHEY_SIMPLEX, 0.5, 1)
        label_y1 = max(y1 - th - 4, 0)
        cv2.rectangle(result, (x1, label_y1 - th - 4), (x1 + tw + 4, label_y1), color, -1)

        # 绘制标签文字
        cv2.putText(result, label, (x1 + 2, label_y1 - 2),
                       cv2.FONT_HERSHEY_SIMPLEX, 0.5, (255, 255, 255), 1)

    return result


def draw_roi(
    image: np.ndarray,
    roi: dict,
    color: tuple = (0, 255, 0),
    thickness: int = 2,
    dashed: bool = True,
) -> np.ndarray:
    """绘制ROI区域"""
    result = image.copy()
    x, y, w, h = roi['x'], roi['y'], roi['width'], roi['height']
    pts = [[x, y], [x + w, y], [x + w, y + h], [x, y + h]]

    if dashed:
        cv2.polylines(result, [np.array(pts)], True, color, thickness, dashPattern=[8, 4])
    else:
        cv2.polylines(result, [np.array(pts)], True, color, thickness)

    cv2.putText(result, roi.get('name', ''), (int(x), int(y) - 5),
                   cv2.FONT_HERSHEY_SIMPLEX, 0.6, color, 1)
    return result


def create_thumbnail(image: np.ndarray, size: tuple = (200, 150)) -> np.ndarray:
    """创建缩略图"""
    h, w = image.shape[:2]
    scale = min(size[0] / w, size[1] / h)
    new_size = (int(w * scale), int(h * scale))
    return cv2.resize(image, new_size)


def resize_to_max(
    image: np.ndarray,
    max_width: int = 1920,
    max_height: int = 1080,
) -> np.ndarray:
    """限制最大尺寸的等比例缩放"""
    h, w = image.shape[:2]
    if w <= max_width and h <= max_height:
        return image
    scale = min(max_width / w, max_height / h)
    return cv2.resize(image, (int(w * scale), int(h * scale)))
