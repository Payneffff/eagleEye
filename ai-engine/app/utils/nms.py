"""
NMS (Non-Maximum Suppression) 非极大值抑制
"""

import numpy as np
from typing import List, Dict


def nms(boxes: np.ndarray, scores: np.ndarray, iou_threshold: float = 0.45) -> List[int]:
    """
    标准NMS算法

    Args:
        boxes: (N, 4) 格式 [x1, y1, x2, y2]
        scores: (N,) 置信度分数
        iou_threshold: IoU阈值

    Returns:
        保留的索引列表
    """
    if len(boxes) == 0:
        return []

    x1 = boxes[:, 0]
    y1 = boxes[:, 1]
    x2 = boxes[:, 2]
    y2 = boxes[:, 3]

    areas = (x2 - x1) * (y2 - y1)
    order = scores.argsort()[::-1]

    keep = []
    while order.size > 0:
        i = order[0]
        keep.append(i)

        if order.size == 1:
            break

        xx1 = np.maximum(x1[i], x1[order[1:]])
        yy1 = np.maximum(y1[i], y1[order[1:]])
        xx2 = np.minimum(x2[i], x2[order[1:]])
        yy2 = np.minimum(y2[i], y2[order[1:]])

        inter = np.maximum(0.0, xx2 - xx1) * np.maximum(0.0, yy2 - yy1)
        iou = inter / (areas[i] + areas[order[1:]] - inter)

        inds = np.where(iou <= iou_threshold)[0]

        if len(inds) == 0:
            break

        order = order[inds + 1]

    return keep


def soft_nms(
    boxes: np.ndarray,
    scores: np.ndarray,
    sigma: float = 0.5,
    score_threshold: float = 0.01,
) -> List[int]:
    """
    Soft-NMS算法（适用于重叠目标）

    Args:
        boxes: (N, 4)
        scores: (N,)
        sigma: 高斯衰减参数
        score_threshold: 最低分数阈值

    Returns:
        保留的索引列表
    """
    if len(boxes) == 0:
        return []

    classes = np.ones(len(scores), dtype=np.int32)

    for _ in range(len(scores)):
        top_idx = np.argmax(scores * (classes > 0))
        if scores[top_idx] < score_threshold:
            break

        iou = compute_iou_matrix(boxes[top_idx], boxes)
        decay = np.exp(-(iou ** 2) / sigma)
        scores = scores * decay
        classes[top_idx] = 0

    return np.where(classes == 0)[0].tolist()


def batched_nms(
    boxes_list: List[np.ndarray],
    scores_list: List[np.ndarray],
    class_ids: List[np.ndarray],
    iou_threshold: float = 0.45,
) -> List[List[int]]:
    """
    分类别NMS（每个类别独立执行NMS）

    Args:
        boxes_list: 每个类别的box数组
        scores_list: 每个类别的score数组
        class_ids: 每个检测的类别ID

    Returns:
        每个类别的保留索引
    """
    all_keep = []
    unique_classes = np.unique(np.concatenate(class_ids))

    for cls in unique_classes:
        cls_mask = np.concatenate(class_ids) == cls
        cls_boxes = np.concatenate(boxes_list)[cls_mask] if len(boxes_list) else np.empty((0, 4))
        cls_scores = np.concatenate(scores_list)[cls_mask] if len(scores_list) else np.empty((0,))

        if len(cls_boxes) > 0:
            keep = nms(cls_boxes, cls_scores, iou_threshold)
            original_indices = np.where(cls_mask)[0][keep]
            all_keep.extend(original_indices.tolist())

    return sorted(all_keep)


def compute_iou_matrix(box: np.ndarray, boxes: np.ndarray) -> np.ndarray:
    """计算一个框与多个框的IoU"""
    x1 = np.maximum(box[0], boxes[:, 0])
    y1 = np.maximum(box[1], boxes[:, 1])
    x2 = np.minimum(box[2], boxes[:, 2])
    y2 = np.minimum(box[3], boxes[:, 3])

    inter_area = np.maximum(0, x2 - x1) * np.maximum(0, y2 - y1)
    box_area = (box[2] - box[0]) * (box[3] - box[1])
    areas = (boxes[:, 2] - boxes[:, 0]) * (boxes[:, 3] - boxes[:, 1])

    return inter_area / (box_area + areas - inter_area + 1e-6)


def nms_by_class(
    detections: List[Dict],
    iou_threshold: float = 0.45,
    conf_threshold: float = 0.25,
) -> List[Dict]:
    """
    对检测结果执行分类别NMS

    Args:
        detections: [{'bbox': [...], 'class_id': int, 'confidence': float}, ...]
        iou_threshold: IoU阈值
        conf_threshold: 置信度阈值

    Returns:
        过滤后的检测结果
    """
    if not detections:
        return []

    # 过滤低置信度
    dets = [d for d in detections if d.get('confidence', 0) >= conf_threshold]
    if not dets:
        return []

    boxes = np.array([d['bbox'] for d in dets])
    scores = np.array([d['confidence'] for d in dets])
    class_ids = np.array([d.get('class_id', 0) for d in dets])

    keep_indices = batched_nms([boxes], [scores], [class_ids], iou_threshold)
    keep_indices = list(set(keep_indices))

    return [dets[i] for i in keep_indices]
