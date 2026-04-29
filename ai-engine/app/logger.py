"""
EagleEye AI Engine - 日志配置

统一日志管理，支持控制台和文件输出
"""

import logging
import sys
from typing import Optional


def setup_logger(
    name: str = "eagleeye",
    level: str = "INFO",
    fmt: Optional[str] = None,
    file_path: Optional[str] = None,
    max_bytes: int = 10 * 1024 * 1024,
    backup_count: int = 5,
) -> logging.Logger:
    """
    配置并返回logger实例

    Args:
        name: logger名称
        level: 日志级别 (DEBUG, INFO, WARNING, ERROR, CRITICAL)
        fmt: 日志格式
        file_path: 日志文件路径 (None则不输出到文件)
        max_bytes: 单个文件最大字节数
        backup_count: 保留的备份文件数

    Returns:
        配置好的Logger实例
    """
    logger = logging.getLogger(name)
    logger.setLevel(getattr(logging, level.upper(), logging.INFO))

    if not fmt:
        fmt = "%(asctime)s [%(levelname)s] %(name)s:%(lineno)d: %(message)s"

    formatter = logging.Formatter(fmt, datefmt="%Y-%m-%d %H:%M:%S")

    # 控制台处理器
    console_handler = logging.StreamHandler(sys.stdout)
    console_handler.setLevel(logging.DEBUG)
    console_handler.setFormatter(formatter)
    logger.addHandler(console_handler)

    # 文件处理器
    if file_path:
        from logging.handlers import RotatingFileHandler
        try:
            file_handler = RotatingFileHandler(
                file_path,
                maxBytes=max_bytes,
                backupCount=backup_count,
                encoding="utf-8",
            )
            file_handler.setLevel(logging.DEBUG)
            file_handler.setFormatter(formatter)
            logger.addHandler(file_handler)
        except (OSError, IOError) as e:
            logger.warning(f"Cannot create log file at {file_path}: {e}")

    return logger


# 全局默认logger
log = setup_logger()
