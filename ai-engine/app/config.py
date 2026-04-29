"""
EagleEye AI Engine - 配置管理

支持环境变量、YAML配置文件、命令行参数
"""

import os
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any


@dataclass
class ServerConfig:
    """服务器配置"""
    host: str = "0.0.0.0"
    port: int = 8004
    workers: int = 1
    cors_origins: str = "*"
    debug: bool = False


@dataclass
class ModelConfig:
    """模型配置"""
    detector_path: str = "models/yolo11x.engine"
    detector_type: str = "tensorrt"
    helmet_model_path: Optional[str] = None
    vest_model_path: Optional[str] = None
    input_size: tuple = (640, 640)
    conf_threshold: float = 0.45
    iou_threshold: float = 0.45
    max_detections: int = 300


@dataclass
class InferenceConfig:
    """推理配置"""
    batch_size: int = 8
    target_fps: float = 10.0
    batch_wait_ms: int = 50
    enable_cache: bool = True
    cache_ttl: float = 2.0
    cache_max_size: int = 1000


@dataclass
class GPUConfig:
    """GPU配置"""
    device_id: int = 0
    warning_threshold: float = 85.0
    critical_threshold: float = 95.0
    memory_pool_detector_mb: int = 4096
    memory_pool_classifier_mb: int = 2048
    memory_pool_frame_buffer_mb: int = 2048
    memory_pool_temp_mb: int = 1024


@dataclass
class StreamConfig:
    """视频流配置"""
    default_fps: float = 10.0
    default_resize_width: Optional[int] = 640
    buffer_size: int = 10
    max_retries: int = 5
    retry_interval: float = 3.0


@dataclass
class AlertConfig:
    """告警配置"""
    suppress_duration: float = 10.0
    notify_internal: bool = True
    notify_websocket: bool = True
    notify_webhook: bool = False
    webhook_url: Optional[str] = None


@dataclass
class LoggingConfig:
    """日志配置"""
    level: str = "INFO"
    format: str = "%(asctime)s [%(levelname)s] %(name)s: %(message)s"
    file_path: Optional[str] = None
    max_bytes: int = 10 * 1024 * 1024
    backup_count: int = 5


@dataclass
class AppConfig:
    """应用总配置"""
    server: ServerConfig = field(default_factory=ServerConfig)
    model: ModelConfig = field(default_factory=ModelConfig)
    inference: InferenceConfig = field(default_factory=InferenceConfig)
    gpu: GPUConfig = field(default_factory=GPUConfig)
    stream: StreamConfig = field(default_factory=StreamConfig)
    alert: AlertConfig = field(default_factory=AlertConfig)
    logging: LoggingConfig = field(default_factory=LoggingConfig)

    @classmethod
    def from_env(cls) -> "AppConfig":
        """从环境变量加载配置"""
        return cls(
            server=ServerConfig(
                host=os.getenv("HOST", "0.0.0.0"),
                port=int(os.getenv("PORT", "8004")),
                workers=int(os.getenv("WORKERS", "1")),
                debug=os.getenv("DEBUG", "").lower() in ("1", "true", "yes"),
            ),
            model=ModelConfig(
                detector_path=os.getenv("ENGINE_PATH", "models/yolo11x.engine"),
                helmet_model_path=os.getenv("HELMET_MODEL_PATH") or None,
                vest_model_path=os.getenv("VEST_MODEL_PATH") or None,
                input_size=tuple(map(int, os.getenv("INPUT_SIZE", "640,640").split(","))),
                conf_threshold=float(os.getenv("CONF_THRESHOLD", "0.45")),
                iou_threshold=float(os.getenv("IOU_THRESHOLD", "0.45")),
            ),
            inference=InferenceConfig(
                batch_size=int(os.getenv("BATCH_SIZE", "8")),
                target_fps=float(os.getenv("TARGET_FPS", "10")),
                batch_wait_ms=int(os.getenv("BATCH_WAIT_MS", "50")),
                cache_max_size=int(os.getenv("CACHE_MAX_SIZE", "1000")),
            ),
            gpu=GPUConfig(
                device_id=int(os.getenv("GPU_DEVICE_ID", "0")),
                warning_threshold=float(os.getenv("GPU_WARN_THRESHOLD", "85")),
                critical_threshold=float(os.getenv("GPU_CRITICAL_THRESHOLD", "95")),
            ),
        )

    def to_dict(self) -> Dict[str, Any]:
        """转换为字典（用于API返回）"""
        import dataclasses
        result = {}
        for k, v in dataclasses.asdict(self).items():
            if isinstance(v, dataclasses.dataclass):
                result[k] = dataclasses.asdict(v)
            else:
                result[k] = v
        return result


def get_config() -> AppConfig:
    """获取全局配置实例"""
    config_file = os.getenv("CONFIG_FILE", "config/model_config.yaml")

    if os.path.exists(config_file):
        try:
            import yaml
            with open(config_file) as f:
                raw = yaml.safe_load(f)
            # 简单的YAML到配置映射
            cfg = AppConfig()
            if 'server' in raw: cfg.server.__dict__.update(raw['server'])
            if 'model' in raw: cfg.model.__dict__.update(raw['model'])
            if 'inference' in raw: cfg.inference.__dict__.update(raw['inference'])
            if 'gpu' in raw: cfg.gpu.__dict__.update(raw['gpu'])
            return cfg
        except ImportError:
            pass

    return AppConfig.from_env()
