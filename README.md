# EagleEye 鹰眼 - 安防监控智能识别系统

面向企业级私有化部署的智能安防监控识别系统，支持多路视频流接入，通过 AI 实现实时检测与告警。

## 技术栈

| 层级 | 技术 | 版本 |
|------|------|------|
| 后端 | Go / Gin / GORM / JWT / gRPC | 1.24+ |
| AI引擎 | Python / FastAPI / YOLO11 / TensorRT | 3.13+ |
| 前端 | Vue 3 / TypeScript / Shadcn Vue / TailwindCSS 4 | 3.6+ |
| 数据库 | PostgreSQL 17 / InfluxDB 3 Core / Redis 8.0 | - |
| 存储 | MinIO | - |

## 功能模块

- **用户与权限管理** - JWT认证、RBAC角色权限、部门管理
- **设备管理** - 多协议接入(RTSP/RTMP/ONVIF/GB28181/海康SDK/大华SDK)、批量导入、状态监控
- **实时监控** - 1/4/9/16分屏、WebRTC/FLV/HLS多协议播放、云台控制
- **录像回放** - 时间轴检索、倍速播放、截图下载
- **AI识别管理** - 动态检测类型（内置12种+自定义扩展）、ROI区域绘制、置信度/检测频率/时间计划配置
- **告警管理** - 规则引擎、多级别告警、抑制策略、WebSocket实时推送、批量处理
- **数据统计** - ECharts可视化、告警/识别/设备多维统计、报表导出
- **系统管理** - 配置管理、操作日志、服务状态/资源监控
- **模型管理** - YOLO模型上传/切换、自定义训练模型集成、TensorRT加速
- **开放接入** - REST API、WebSocket/SSE推送、Webhook回调

## 内置检测类型

| 代码 | 名称 | 分类 | 说明 |
|------|------|------|------|
| person_intrusion | 人员入侵 | 安全 | 检测区域入侵人员 |
| helmet_missing | 未戴安全帽 | 安全 | 检测人员是否佩戴安全帽 |
| vest_missing | 未穿反光衣 | 安全 | 检测人员是否穿反光衣 |
| vehicle_detection | 车辆检测 | 交通 | 检测各类车辆 |
| smoke_fire | 烟火检测 | 安全 | 检测火焰和烟雾 |
| area_occupancy | 区域占用 | 安全 | 检测区域占用情况 |
| loitering | 徘徊滞留 | 安全 | 检测异常滞留行为 |
| fall_detection | 跌倒检测 | 安全 | 检测人员跌倒 |
| boundary_crossing | 越界检测 | 安全 | 检测越线行为 |
| person_gathering | 人员聚集 | 安全 | 检测人员聚集 |
| vehicle_parking | 车辆违停 | 交通 | 检测违规停车 |
| face_recognition | 人脸识别 | 身份 | 人脸检测与识别 |

> 检测类型支持动态扩展，系统内置以上类型，可通过管理界面添加自定义检测类型。

## 自定义模型训练

系统基于 YOLO11 + TensorRT 架构，支持自定义模型训练和部署：

1. **数据准备** - 收集标注数据（支持 YOLO 格式）
2. **模型训练** - 使用 Ultralytics YOLO11 训练自定义模型
   ```bash
   yolo train model=yolo11m.pt data=custom.yaml epochs=100 imgsz=640
   ```
3. **模型导出** - 导出为 TensorRT 引擎
   ```bash
   yolo export model=best.pt format=engine half=True
   ```
4. **模型上传** - 通过管理界面上传训练好的模型文件
5. **模型切换** - 在模型管理页面设置默认模型，即时生效

## 项目结构

```
eagleEye/
├── frontend/                    # 前端项目
│   ├── src/
│   │   ├── api/                 # API接口层
│   │   ├── components/          # 公共组件
│   │   ├── composables/         # 组合式函数
│   │   ├── lib/                 # 工具库（constants/websocket/utils）
│   │   ├── router/              # 路由配置
│   │   ├── stores/              # Pinia状态管理
│   │   ├── types/               # TypeScript类型定义
│   │   └── views/               # 页面视图
│   └── .env                     # 环境变量
├── backend/                     # 后端项目
│   ├── cmd/server/              # 程序入口
│   ├── internal/
│   │   ├── api/                 # HTTP层（handler/middleware/router）
│   │   ├── config/              # 配置加载
│   │   ├── dao/                 # 数据访问层
│   │   ├── model/               # 数据模型（entity/dto/request）
│   │   ├── pkg/                 # 公共包（errorx/response/logger）
│   │   └── service/             # 业务逻辑层
│   ├── pkg/sdk/camera/          # 摄像头SDK封装
│   └── .env                     # 环境变量（需配置）
├── ai-engine/                   # AI推理引擎
└── docs/                        # 项目文档
```

## 快速开始

### 环境要求

- Go 1.24+
- Node.js 20+
- Python 3.13+ (AI引擎)
- PostgreSQL 17+
- Redis 8.0+
- NVIDIA GPU + CUDA 12.8+ (AI推理)
- MinIO (对象存储)

### 后端配置

1. 复制并编辑环境变量：
   ```bash
   cp .env.example .env
   # 必须配置以下变量：
   # DB_PASSWORD=你的数据库密码
   # JWT_SECRET=你的JWT密钥（必须修改！）
   # MINIO_ACCESS_KEY=你的MinIO访问密钥
   # MINIO_SECRET_KEY=你的MinIO密钥
   ```

2. 初始化数据库：
   ```bash
   go run scripts/init_db.go
   ```

3. 启动服务：
   ```bash
   go run cmd/server/main.go
   ```

### 前端配置

1. 安装依赖：
   ```bash
   cd frontend
   npm install
   ```

2. 配置环境变量（`.env`）：
   ```
   VITE_API_BASE_URL=/api/v1
   VITE_WS_URL=ws://localhost:8080/ws
   VITE_APP_TITLE=EagleEye 安防监控智能识别系统
   ```

3. 启动开发服务器：
   ```bash
   npm run dev
   ```

### AI引擎

详见 [AI模型部署方案](docs/06-AI模型部署方案.md)

## API文档

详见 [API接口规范](docs/04-API接口规范.md)

主要接口模块：
- `POST /api/v1/auth/login` - 登录
- `GET /api/v1/ai-config/detect-types` - 获取检测类型列表
- `POST /api/v1/ai-config/detect-types` - 创建自定义检测类型
- `GET /api/v1/ai-models` - 获取模型列表
- `POST /api/v1/ai-models` - 上传新模型
- `GET /api/v1/channels/:id/stream-url` - 获取视频流地址
- `GET /api/v1/alerts` - 告警列表
- `GET /api/v1/statistics/dashboard` - 首页统计

## 性能指标

| 指标 | 目标 |
|------|------|
| 并发视频流 | 50路 |
| AI推理延迟 | 单帧 < 50ms |
| 告警延迟 | < 3秒 |
| API P99响应 | < 100ms |
| 识别精度 | mAP >= 90% |

## License

Private - 内部使用
