# EagleEye 项目开发规范

## 1. 前端样式规范（强制）

### 1.1 TailwindCSS 优先
- **所有组件样式必须使用 TailwindCSS 工具类**
- 禁止在 `<style>` 标签中编写自定义 CSS
- **禁止使用 `scoped` 属性** — 所有 Vue 组件不得包含 `<style scoped>`
- 需要动态样式时使用 `:class` 绑定或内联 style 对象

### 1.2 工具函数
- 使用 `@/lib/utils.ts` 中的 `cn()` 函数合并类名
- 使用 `clsx` 做条件类名判断
- 使用 `tailwind-merge` 解决类名冲突
- 使用 `class-variance-authority` (CVA) 做组件变体管理

### 1.3 色彩系统
通过 `@theme` 在 `src/styles/index.css` 中定义项目色彩变量：
```css
@theme {
  --color-primary: #667eea;
  --color-primary-dark: #5a6fd6;
  --color-secondary: #764ba2;
  --color-danger: #ef4444;
  --color-warning: #f59e0b;
  --color-success: #22c55e;
}
```

### 1.4 组件示例（正确写法）
```vue
<template>
  <div class="flex items-center gap-3 rounded-xl bg-white p-4 shadow-sm">
    <span :class="['font-medium', isActive ? 'text-green-600' : 'text-gray-500']">
      {{ label }}
    </span>
  </div>
</template>
```

## 2. 后端开发规范

### 2.1 分层架构
```
api (handler) → service → dao → model
```
- Handler: 仅处理 HTTP 请求/响应，参数校验
- Service: 业务逻辑，事务控制
- DAO: 数据库操作，SQL 执行
- Model: 实体定义，DTO，Request

### 2.2 统一响应格式
```json
{
  "code": 200,
  "message": "success",
  "data": {},
  "timestamp": 1700000000000,
  "request_id": "uuid"
}
```

### 2.3 错误码规范
- 100xxx: 认证授权
- 200xxx: 用户模块
- 300xxx: 设备模块
- 400xxx: 告警模块
- 500xxx: 系统通用

### 2.4 性能红线
- API P99 响应时间 < 100ms
- 数据库查询单次 < 50ms
- 并发支持 50 路视频流处理

## 3. AI 引擎规范

### 3.1 模型要求
- 主检测模型: YOLO11 + TensorRT
- 分类模型: ONNX Runtime / TensorRT
- 推理延迟: 单帧 < 30ms (GPU)

### 3.2 检测类型
| 类型代码 | 名称 | 说明 |
|---------|------|------|
| person_intrusion | 人员入侵 | 区域入侵检测 |
| helmet_missing | 未戴安全帽 | 安全帽识别 |
| vest_missing | 未穿反光衣 | 反光衣识别 |
| vehicle_detection | 车辆检测 | 各类车辆 |
| smoke_fire | 烟火检测 | 火焰烟雾 |
| area_occupancy | 区域占用 | 占用检测 |
| loitering | 徘徊滞留 | 异常滞留 |
| fall_detection | 跌倒检测 | 人员跌倒 |

## 4. Git 提交规范
```
feat: 新功能
fix: 修复bug
docs: 文档更新
style: 样式调整(仅Tailwind)
refactor: 重构
perf: 性能优化
test: 测试相关
chore: 构建/工具
```
