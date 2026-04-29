"""
检测结果可视化工具

用于生成带标注的图像、视频帧、统计图表等
"""

import cv2
import numpy as np
from typing import List, Dict, Optional
import os


def draw_detection_overlay(
    image: np.ndarray,
    detections: List[Dict],
    class_names: Dict[int, str] = None,
    line_thickness: int = 2,
    show_confidence: bool = True,
) -> np.ndarray:
    """
    绘制检测叠加层（生产级版本）

    Args:
        image: BGR图像
        detections: 检测结果列表
        class_names: 类别名称映射 {id: name}
        line_thickness: 线条粗细
        show_confidence: 是否显示置信度

    Returns:
        带标注的图像
    """
    result = image.copy()

    # 预定义颜色表（按类别）
    color_palette = [
        (255, 0, 0),      # 0: red - person_intrusion
        (0, 165, 255),    # 1: orange - helmet_missing
        (255, 255, 0),   # 2: cyan - vest_missing
        (0, 255, 0),      # 3: green - vehicle_detection
        (128, 0, 128),    # 4: purple - smoke_fire
        (255, 128, 0),    # 5: orange - area_occupancy
        (0, 128, 255),    # 6: blue - loitering
        (255, 0, 255),    # 7: magenta - fall_detection
    ]

    for det in detections:
        bbox = det.get('bbox', [])
        if len(bbox) != 4:
            continue

        x1, y1, x2, y2 = map(int, bbox)
        cls_id = det.get('class_id', 0)
        conf = det.get('confidence', 0)
        cls_name = class_names.get(cls_id, f"class_{cls_id}") if class_names else str(cls_id)

        color = color_palette[cls_id % len(color_palette)]

        # 根据告警级别选择颜色
        level = det.get('level', 3)
        if level == 1: color = (220, 20, 60)       # 紧急 - 深红
        elif level == 2: color = (230, 120, 0)     # 重要 - 橙色
        elif level == 3: color = (30, 100, 200)     # 一般 - 蓝色
        else: color = (150, 150, 150)           # 提示 - 灰色

        # 绘制填充矩形（半透明）
        overlay = result.copy()
        cv2.rectangle(overlay, (x1, y1), (x2, y2), color, -1)
        cv2.addWeighted(overlay, 0.25, result, 0.75, result)

        # 绘制边框
        cv2.rectangle(result, (x1, y1), (x2, y2), color, line_thickness)

        # 标签内容
        label_text = cls_name
        if show_confidence:
            label_text += f" {conf:.0%}"

        # 标签背景和文字
        font = cv2.FONT_HERSHEY_SIMPLEX
        font_scale = 0.55
        thickness = 1
        (tw, th), _ = cv2.getTextSize(label_text, font, font_scale, thickness)

        label_y1 = max(y1 - th - 8, 0)
        label_bg_y2 = label_y1 + th + 8

        # 圆角矩形背景
        radius = 4
        cv2.rectangle(result, (x1, label_y1 - 4), (x1 + tw + 8, label_bg_y2),
                       color, -1)

        # 文字
        cv2.putText(result, label_text, (x1 + 4, label_y1 - 2 + th // 2),
                       font, font_scale, (255, 255, 255), thickness)

    return result


def draw_roi_regions(
    image: np.ndarray,
    regions: List[Dict],
    active_region_id: Optional[int] = None,
) -> np.ndarray:
    """绘制ROI区域"""
    result = image.copy()

    for region in regions:
        rid = region.get('id', 0)
        x, y, w, h = region.get('x', 0), region.get('y', 0), region.get('width', 0), region.get('height', 0)
        name = region.get('name', '')
        enabled = region.get('enabled', True)

        pts = [[x, y], [x + w, y], [x + w, y + h], [x, y + h]]

        is_active = (active_region_id == rid)

        if not enabled:
            color = (180, 180, 180)
            linestyle = cv2.LINE_4
        elif is_active:
            color = (0, 200, 80)
            linestyle = cv2.LINE_SOLID
            thickness = 3
        else:
            color = (60, 140, 200)
            linestyle = cv2.LINE_SOLID
            thickness = 2

        cv2.polylines(result, [np.array(pts)], True, color, thickness or 2, linestyle=linestyle)

        # 区域标签
        if name:
            text_color = (255, 255, 255) if enabled else (160, 160, 160)
            cv2.putText(result, name, (int(x) + 4, int(y) + 16),
                           cv2.FONT_HERSHEY_SIMPLEX, 0.5, text_color, 1)

    return result


def create_detection_summary_image(
    detections: List[Dict],
    width: int = 800,
    height: int = 400,
) -> np.ndarray:
    """
    创建检测结果汇总图（缩略图网格）

    Args:
        detections: 检测结果列表（每个需包含snapshot字段或image字段）
        width: 输出图像宽度
        height: 输出图像高度

    Returns:
        汇总图
    """
    canvas = np.ones((height, width, 3), dtype=np.uint8) * 40

    cols = min(len(detections), 8)
    rows = (len(detections) + cols - 1) // cols
    cell_w = width // cols
    cell_h = height // max(rows, 1)

    for i, det in enumerate(detections[:cols * rows]):
        row = i // cols
        col = i % cols
        x = col * cell_w
        y = row * cell_h

        cell = canvas[y:y+cell_h, x:x+cell_w]
        cell[:] = 30  # 灰色背景

        # 尝试绘制检测框
        bbox = det.get('bbox', [])
        if len(bbox) == 4:
            bx1 = int(bbox[0] / (det.get('img_width', 1920) or 1920) * cell_w)
            by1 = int(bbox[1] / (det.get('img_height', 1080) or 1080) * cell_h)
            bx2 = int(bbox[2] / (det.get('img_width', 1920) or 1920) * cell_w)
            by2 = int(bbox[3] / (det.get('img_height', 1080) or 1080) * cell_h)
            cv2.rectangle(cell, (x + bx1, y + by1), (x + bx2, y + by2), (0, 200, 80), 1)

        # 序号
        cv2.putText(cell, f"#{i+1}", (x + 4, y + 14),
                       cv2.FONT_HERSHEY_SIMPLEX, 0.35, (180, 180, 180), 1)

    return canvas


def save_detection_result(
    image: np.ndarray,
    detections: List[Dict],
    output_dir: str,
    channel_id: int,
    timestamp: str,
    format: str = 'jpg',
) -> str:
    """
    保存检测结果图像

    Returns:
        保存后的文件路径
    """
    os.makedirs(output_dir, exist_ok=True)

    annotated = draw_detection_overlay(image, detections)

    filename = f"ch{channel_id}_{timestamp.replace(':', '-').replace(' ', '_')}.{format}"
    filepath = os.path.join(output_dir, filename)

    ext = format.lower()
    params = [cv2.IMWRITE_JPEG_QUALITY, 90] if ext == 'jpg' else []
    cv2.imwrite(filepath, annotated, *params)

    return filepath
