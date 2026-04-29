# EagleEye 安防监控识别系统 - API接口规范

> 文档版本: v1.1  
> 编写日期: 2026-04-29  
> 更新日期: 2026-04-29  
> 协议: HTTP REST API + WebSocket  
> 数据格式: JSON  
> 字符编码: UTF-8

---

## 技术栈版本说明

| 技术 | 版本 | 说明 |
|------|------|------|
| Go | 1.24.2+ | 后端开发语言 |
| Gin | 1.10.0+ | Web框架 |
| GORM | 2.0.37+ | ORM框架 |
| JWT | v5.2.2+ | 认证库 |
| swaggo | 1.16.4+ | API文档生成 |
| PostgreSQL | 17.x | 主数据库 |
| InfluxDB 3 Core | 3.x | 时序数据库 |
| Redis | 8.0+ | 缓存/队列 |
| gRPC | 1.71.0+ | 服务间通信 |
| Protocol Buffers | 5.29.0+ | 序列化协议 |

---

## 1. 接口规范

### 1.1 基础信息

| 项目 | 说明 |
|------|------|
| 基础URL | `https://api.eagleeye.com/api/v1` |
| 协议 | HTTPS |
| 请求方式 | GET / POST / PUT / DELETE / PATCH |
| 数据格式 | JSON (Content-Type: application/json) |
| 字符编码 | UTF-8 |
| 时间格式 | ISO 8601 (YYYY-MM-DDTHH:mm:ssZ) |
| 日期格式 | YYYY-MM-DD |

### 1.2 认证方式

#### JWT Token 认证
```
Authorization: Bearer {access_token}
```

#### Token 获取
```http
POST /auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "hashed_password"
}
```

#### Token 刷新
```http
POST /auth/refresh
Authorization: Bearer {refresh_token}
```

### 1.3 通用响应格式

#### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": { ... },
  "timestamp": 1714385400,
  "request_id": "req_abc123"
}
```

#### 错误响应
```json
{
  "code": 400,
  "message": "请求参数错误",
  "data": null,
  "error": {
    "field": "username",
    "detail": "用户名不能为空"
  },
  "timestamp": 1714385400,
  "request_id": "req_abc123"
}
```

### 1.4 状态码

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 201 | 创建成功 |
| 204 | 无内容（删除成功） |
| 400 | 请求参数错误 |
| 401 | 未认证 |
| 403 | 无权限 |
| 404 | 资源不存在 |
| 409 | 资源冲突 |
| 422 | 验证错误 |
| 429 | 请求过于频繁 |
| 500 | 服务器内部错误 |

### 1.5 分页参数

| 参数 | 类型 | 说明 | 默认值 |
|------|------|------|--------|
| page | int | 页码 | 1 |
| page_size | int | 每页条数 | 20 |
| sort | string | 排序字段 | id |
| order | string | 排序方向 (asc/desc) | desc |

#### 分页响应
```json
{
  "code": 200,
  "data": {
    "list": [...],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 100,
      "total_pages": 5,
      "has_next": true,
      "has_prev": false
    }
  }
}
```

---

## 2. 认证接口

### 2.1 用户登录
```http
POST /auth/login
```

**请求参数**
```json
{
  "username": "string",     // 用户名
  "password": "string",     // 密码 (MD5加密后)
  "captcha": "string",      // 验证码 (可选)
  "captcha_key": "string"   // 验证码标识 (可选)
}
```

**响应数据**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 7200,
  "user": {
    "id": 1,
    "username": "admin",
    "nickname": "管理员",
    "avatar": "https://...",
    "roles": ["admin"],
    "permissions": ["*"]
  }
}
```

### 2.2 用户登出
```http
POST /auth/logout
Authorization: Bearer {access_token}
```

### 2.3 获取当前用户
```http
GET /auth/me
Authorization: Bearer {access_token}
```

### 2.4 修改密码
```http
PUT /auth/password
Authorization: Bearer {access_token}
```

**请求参数**
```json
{
  "old_password": "string",
  "new_password": "string",
  "confirm_password": "string"
}
```

---

## 3. 用户管理接口

### 3.1 用户列表
```http
GET /users?page=1&page_size=20&keyword=&dept_id=&status=
```

**查询参数**
| 参数 | 类型 | 说明 |
|------|------|------|
| keyword | string | 用户名/昵称/手机号模糊搜索 |
| dept_id | int | 部门ID筛选 |
| status | int | 状态筛选 (0/1) |

**响应数据**
```json
{
  "list": [
    {
      "id": 1,
      "username": "admin",
      "nickname": "管理员",
      "email": "admin@example.com",
      "phone": "13800138000",
      "avatar": "https://...",
      "dept_id": 1,
      "dept_name": "技术部",
      "status": 1,
      "last_login_time": "2024-04-29T10:30:00Z",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "pagination": { ... }
}
```

### 3.2 创建用户
```http
POST /users
```

**请求参数**
```json
{
  "username": "string",      // 必填，唯一
  "password": "string",      // 必填
  "nickname": "string",
  "email": "string",
  "phone": "string",
  "dept_id": 0,
  "role_ids": [1, 2],
  "status": 1
}
```

### 3.3 获取用户详情
```http
GET /users/{id}
```

### 3.4 更新用户
```http
PUT /users/{id}
```

### 3.5 删除用户
```http
DELETE /users/{id}
```

### 3.6 重置密码
```http
POST /users/{id}/reset-password
```

**响应数据**
```json
{
  "new_password": "random_password_123"
}
```

---

## 4. 角色权限接口

### 4.1 角色列表
```http
GET /roles
```

### 4.2 创建角色
```http
POST /roles
```

**请求参数**
```json
{
  "role_name": "操作员",
  "role_code": "operator",
  "description": "",
  "data_scope": 1,
  "menu_ids": [1, 2, 3],
  "status": 1
}
```

### 4.3 获取角色详情
```http
GET /roles/{id}
```

### 4.4 更新角色
```http
PUT /roles/{id}
```

### 4.5 删除角色
```http
DELETE /roles/{id}
```

### 4.6 获取权限树
```http
GET /permissions/tree
```

**响应数据**
```json
{
  "menus": [
    {
      "id": 1,
      "parent_id": 0,
      "menu_name": "系统管理",
      "menu_type": 1,
      "children": [
        {
          "id": 2,
          "parent_id": 1,
          "menu_name": "用户管理",
          "menu_type": 2,
          "permission": "system:user:list"
        }
      ]
    }
  ]
}
```

---

## 5. 设备管理接口

### 5.1 设备列表
```http
GET /devices?page=1&page_size=20&keyword=&protocol=&online_status=&dept_id=
```

**响应数据**
```json
{
  "list": [
    {
      "id": 1,
      "device_code": "DEV001",
      "device_name": "大门摄像头",
      "device_type": 1,
      "device_type_name": "IPC",
      "protocol": "RTSP",
      "manufacturer": "海康",
      "model": "DS-2CD3T25",
      "ip_address": "192.168.1.100",
      "port": 554,
      "channel_count": 1,
      "online_status": 1,
      "last_online_time": "2024-04-29T10:30:00Z",
      "ptz_enabled": 1,
      "dept_id": 1,
      "dept_name": "技术部",
      "location": "大门入口",
      "status": 1,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "pagination": { ... }
}
```

### 5.2 创建设备
```http
POST /devices
```

**请求参数**
```json
{
  "device_code": "DEV001",
  "device_name": "大门摄像头",
  "device_type": 1,
  "protocol": "RTSP",
  "manufacturer": "海康",
  "model": "DS-2CD3T25",
  "ip_address": "192.168.1.100",
  "port": 554,
  "username": "admin",
  "password": "encrypted_password",
  "stream_url": "rtsp://admin:pass@192.168.1.100:554/live",
  "dept_id": 1,
  "location": "大门入口",
  "longitude": 116.397428,
  "latitude": 39.90923,
  "ptz_enabled": 1
}
```

### 5.3 获取设备详情
```http
GET /devices/{id}
```

### 5.4 更新设备
```http
PUT /devices/{id}
```

### 5.5 删除设备
```http
DELETE /devices/{id}
```

### 5.6 设备批量导入
```http
POST /devices/import
Content-Type: multipart/form-data

file: Excel文件
```

**响应数据**
```json
{
  "total": 100,
  "success": 98,
  "failed": 2,
  "errors": [
    {
      "row": 5,
      "message": "设备编码已存在"
    }
  ]
}
```

### 5.7 刷新设备状态
```http
POST /devices/{id}/refresh-status
```

### 5.8 通道列表
```http
GET /devices/{device_id}/channels
```

**响应数据**
```json
{
  "list": [
    {
      "id": 1,
      "channel_no": 1,
      "channel_name": "通道1",
      "stream_url": "rtsp://...",
      "online_status": 1,
      "ai_enabled": 1,
      "ai_config_id": 1,
      "ptz_enabled": 1,
      "status": 1
    }
  ]
}
```

### 5.9 更新通道
```http
PUT /channels/{id}
```

**请求参数**
```json
{
  "channel_name": "大门主通道",
  "ai_enabled": 1,
  "status": 1
}
```

---

## 6. 云台控制接口

### 6.1 云台方向控制
```http
POST /channels/{channel_id}/ptz/direction
```

**请求参数**
```json
{
  "direction": "up",        // up/down/left/right/leftup/leftdown/rightup/rightdown
  "speed": 50,              // 速度 1-100
  "duration": 500           // 持续时间(ms)，0表示一直移动
}
```

### 6.2 云台变焦控制
```http
POST /channels/{channel_id}/ptz/zoom
```

**请求参数**
```json
{
  "action": "in",           // in/out
  "speed": 50
}
```

### 6.3 云台聚焦控制
```http
POST /channels/{channel_id}/ptz/focus
```

**请求参数**
```json
{
  "action": "near",         // near/far
  "speed": 50
}
```

### 6.4 设置预置位
```http
POST /channels/{channel_id}/ptz/presets
```

**请求参数**
```json
{
  "preset_no": 1,
  "preset_name": "大门"
}
```

### 6.5 调用预置位
```http
POST /channels/{channel_id}/ptz/presets/{preset_no}/call
```

### 6.6 删除预置位
```http
DELETE /channels/{channel_id}/ptz/presets/{preset_no}
```

### 6.7 获取预置位列表
```http
GET /channels/{channel_id}/ptz/presets
```

---

## 7. AI配置接口

### 7.1 获取通道AI配置
```http
GET /channels/{channel_id}/ai-config
```

**响应数据**
```json
{
  "id": 1,
  "config_name": "大门AI配置",
  "channel_id": 1,
  "detect_person": 1,
  "detect_vehicle": 1,
  "detect_helmet": 1,
  "detect_vest": 1,
  "detect_intrusion": 1,
  "detect_crossline": 0,
  "detect_gather": 0,
  "detect_loiter": 0,
  "detect_fire": 0,
  "detect_parking": 0,
  "confidence_threshold": 0.5,
  "detect_interval": 1,
  "schedule_type": 1,
  "schedule_config": null,
  "suppress_duration": 60,
  "roi_configs": [
    {
      "id": 1,
      "roi_type": 1,
      "roi_name": "检测区域1",
      "coordinates": [
        {"x": 0.1, "y": 0.1},
        {"x": 0.9, "y": 0.1},
        {"x": 0.9, "y": 0.9},
        {"x": 0.1, "y": 0.9}
      ],
      "color": "#FF0000"
    },
    {
      "id": 2,
      "roi_type": 3,
      "roi_name": "警戒线",
      "coordinates": [
        {"x": 0.2, "y": 0.5},
        {"x": 0.8, "y": 0.5}
      ],
      "direction": 1,
      "color": "#FFFF00"
    }
  ],
  "status": 1,
  "updated_at": "2024-04-29T10:30:00Z"
}
```

### 7.2 保存AI配置
```http
PUT /channels/{channel_id}/ai-config
```

**请求参数**
```json
{
  "config_name": "大门AI配置",
  "detect_person": 1,
  "detect_vehicle": 1,
  "detect_helmet": 1,
  "detect_vest": 1,
  "detect_intrusion": 1,
  "confidence_threshold": 0.5,
  "detect_interval": 1,
  "schedule_type": 1,
  "schedule_config": {
    "weekdays": [1, 2, 3, 4, 5],
    "time_ranges": [
      {"start": "08:00", "end": "18:00"}
    ]
  },
  "suppress_duration": 60,
  "roi_configs": [
    {
      "roi_type": 1,
      "roi_name": "检测区域1",
      "coordinates": [...],
      "color": "#FF0000"
    }
  ]
}
```

### 7.3 批量配置AI
```http
POST /ai-config/batch
```

**请求参数**
```json
{
  "channel_ids": [1, 2, 3, 4, 5],
  "config": {
    "detect_person": 1,
    "confidence_threshold": 0.5
  }
}
```

### 7.4 获取识别类型列表
```http
GET /ai-config/detect-types
```

**响应数据**
```json
{
  "list": [
    {
      "code": "person",
      "name": "人员检测",
      "icon": "icon-person",
      "description": "检测画面中的人员"
    },
    {
      "code": "vehicle",
      "name": "车辆检测",
      "icon": "icon-car",
      "description": "检测车辆"
    },
    {
      "code": "helmet",
      "name": "安全帽检测",
      "icon": "icon-helmet",
      "description": "检测人员是否佩戴安全帽"
    }
  ]
}
```

---

## 8. 告警管理接口

### 8.1 告警规则列表
```http
GET /alert-rules?page=1&page_size=20
```

### 8.2 创建告警规则
```http
POST /alert-rules
```

**请求参数**
```json
{
  "rule_name": "人员入侵告警",
  "detect_types": ["person_intrusion"],
  "channel_ids": null,
  "confidence_min": 0.5,
  "time_start": null,
  "time_end": null,
  "alert_level": 2,
  "suppress_enabled": 1,
  "suppress_duration": 300,
  "suppress_scope": 1,
  "notify_internal": 1,
  "notify_websocket": 1,
  "notify_webhook": 0,
  "webhook_url": "",
  "notify_email": 0,
  "email_recipients": "",
  "notify_sms": 0,
  "sms_recipients": ""
}
```

### 8.3 更新告警规则
```http
PUT /alert-rules/{id}
```

### 8.4 删除告警规则
```http
DELETE /alert-rules/{id}
```

### 8.5 告警记录列表
```http
GET /alerts?page=1&page_size=20&channel_id=&alert_type=&alert_level=&status=&start_time=&end_time=
```

**响应数据**
```json
{
  "list": [
    {
      "id": 1,
      "alert_no": "ALT-20240429-0001",
      "channel_id": 1,
      "channel_name": "大门主通道",
      "device_name": "大门摄像头",
      "alert_type": "person_intrusion",
      "alert_type_name": "人员入侵",
      "alert_level": 2,
      "alert_level_name": "重要",
      "alert_title": "检测到人员入侵",
      "alert_content": "在检测区域内发现人员",
      "confidence": 0.95,
      "snapshot_url": "https://minio/...",
      "video_url": "https://minio/...",
      "status": 0,
      "status_name": "未处理",
      "location": "大门入口",
      "alert_time": "2024-04-29T10:30:00Z",
      "created_at": "2024-04-29T10:30:00Z"
    }
  ],
  "pagination": { ... },
  "stats": {
    "total": 100,
    "pending": 50,
    "processing": 20,
    "resolved": 30
  }
}
```

### 8.6 获取告警详情
```http
GET /alerts/{id}
```

### 8.7 确认告警
```http
POST /alerts/{id}/ack
```

### 8.8 处理告警
```http
POST /alerts/{id}/handle
```

**请求参数**
```json
{
  "status": 2,
  "remark": "已处理，确认为误报"
}
```

### 8.9 批量处理告警
```http
POST /alerts/batch-handle
```

**请求参数**
```json
{
  "alert_ids": [1, 2, 3],
  "status": 2,
  "remark": "批量处理"
}
```

### 8.10 告警统计
```http
GET /alerts/statistics?start_date=&end_date=&group_by=day
```

**响应数据**
```json
{
  "overview": {
    "total": 1000,
    "today": 50,
    "week": 300,
    "month": 1000
  },
  "by_type": [
    {"type": "person_intrusion", "name": "人员入侵", "count": 500},
    {"type": "helmet_missing", "name": "未戴安全帽", "count": 300}
  ],
  "by_level": [
    {"level": 1, "name": "紧急", "count": 100},
    {"level": 2, "name": "重要", "count": 400}
  ],
  "trend": [
    {"date": "2024-04-28", "count": 45},
    {"date": "2024-04-29", "count": 50}
  ]
}
```

---

## 9. 实时监控接口

### 9.1 获取播放地址
```http
GET /channels/{channel_id}/stream-url?protocol=webrtc
```

**查询参数**
| 参数 | 类型 | 说明 | 可选值 |
|------|------|------|--------|
| protocol | string | 协议类型 | webrtc/hls/flv/rtmp |

**响应数据**
```json
{
  "channel_id": 1,
  "protocol": "webrtc",
  "play_url": "wss://stream.eagleeye.com/live/1",
  "expires_at": 1714389000
}
```

### 9.2 开始录像
```http
POST /channels/{channel_id}/record/start
```

### 9.3 停止录像
```http
POST /channels/{channel_id}/record/stop
```

### 9.4 抓拍截图
```http
POST /channels/{channel_id}/snapshot
```

**响应数据**
```json
{
  "snapshot_url": "https://minio/...",
  "timestamp": "2024-04-29T10:30:00Z"
}
```

### 9.5 获取录像列表
```http
GET /channels/{channel_id}/recordings?start_time=&end_time=
```

---

## 10. 数据统计接口

### 10.1 首页统计
```http
GET /statistics/dashboard
```

**响应数据**
```json
{
  "devices": {
    "total": 50,
    "online": 48,
    "offline": 2,
    "online_rate": 96
  },
  "channels": {
    "total": 50,
    "ai_enabled": 40
  },
  "alerts": {
    "today": 50,
    "week": 300,
    "pending": 20
  },
  "storage": {
    "total": 2000,
    "used": 1500,
    "free": 500,
    "usage_rate": 75
  }
}
```

### 10.2 识别统计
```http
GET /statistics/detection?start_date=&end_date=&channel_id=
```

### 10.3 设备在线率统计
```http
GET /statistics/device-online?start_date=&end_date=&device_id=
```

---

## 11. 系统管理接口

### 11.1 获取系统配置
```http
GET /system/config
```

### 11.2 更新系统配置
```http
PUT /system/config
```

### 11.3 获取操作日志
```http
GET /system/logs?page=1&page_size=20&username=&operation_type=&start_time=&end_time=
```

### 11.4 获取服务状态
```http
GET /system/services/status
```

**响应数据**
```json
{
  "services": [
    {
      "name": "user-service",
      "status": "running",
      "version": "1.0.0",
      "uptime": "10d 5h 30m",
      "cpu_usage": 5.2,
      "memory_usage": 45.6
    }
  ]
}
```

### 11.5 获取服务器资源
```http
GET /system/resources
```

**响应数据**
```json
{
  "cpu": {
    "usage": 35.5,
    "cores": 16
  },
  "memory": {
    "total": 32,
    "used": 20,
    "free": 12,
    "usage_rate": 62.5
  },
  "disk": {
    "total": 2000,
    "used": 1500,
    "free": 500,
    "usage_rate": 75
  },
  "gpu": {
    "name": "NVIDIA RTX 4090",
    "memory_total": 24,
    "memory_used": 8,
    "utilization": 45
  }
}
```

---

## 12. 开放接口 (Open API)

### 12.1 获取访问令牌
```http
POST /open/auth/token
```

**请求参数**
```json
{
  "app_key": "your_app_key",
  "app_secret": "your_app_secret",
  "scope": "alerts:read devices:read"
}
```

### 12.2 获取设备列表 (Open)
```http
GET /open/devices?page=1&page_size=20
X-App-Key: your_app_key
X-App-Secret: your_app_secret
```

### 12.3 获取告警列表 (Open)
```http
GET /open/alerts?page=1&page_size=20&start_time=&end_time=
X-App-Key: your_app_key
X-App-Secret: your_app_secret
```

### 12.4 确认告警 (Open)
```http
POST /open/alerts/{id}/ack
X-App-Key: your_app_key
X-App-Secret: your_app_secret
```

---

## 13. WebSocket 接口

### 13.1 连接地址
```
wss://api.eagleeye.com/ws?token={access_token}
```

### 13.2 消息格式

#### 客户端发送
```json
{
  "type": "subscribe",
  "channel": "alerts",
  "data": {
    "alert_levels": [1, 2]
  }
}
```

#### 服务端推送
```json
{
  "type": "alert",
  "timestamp": 1714385400,
  "data": {
    "id": 1,
    "alert_no": "ALT-20240429-0001",
    "alert_type": "person_intrusion",
    "alert_level": 2,
    "channel_id": 1,
    "channel_name": "大门主通道",
    "snapshot_url": "https://...",
    "alert_time": "2024-04-29T10:30:00Z"
  }
}
```

### 13.3 消息类型

| 类型 | 方向 | 说明 |
|------|------|------|
| subscribe | C→S | 订阅频道 |
| unsubscribe | C→S | 取消订阅 |
| ping | C→S | 心跳请求 |
| pong | S→C | 心跳响应 |
| alert | S→C | 告警推送 |
| status | S→C | 设备状态变更 |
| error | S→C | 错误消息 |

---

## 14. 附录

### 14.1 错误码列表

| 错误码 | 说明 |
|--------|------|
| 10001 | 用户名或密码错误 |
| 10002 | 用户已被禁用 |
| 10003 | Token已过期 |
| 10004 | 无权限访问 |
| 20001 | 设备不存在 |
| 20002 | 设备离线 |
| 20003 | 通道不存在 |
| 30001 | AI配置错误 |
| 40001 | 告警规则不存在 |
| 50001 | 系统内部错误 |

### 14.2 枚举值定义

详见数据库字典表 `sys_dict`。

---

**文档结束**
