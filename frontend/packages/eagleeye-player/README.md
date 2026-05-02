# @eagleeye/player

可独立复用的 Vue 3 视频监控播放器组件，**零业务依赖**，可集成到任何 Vue 3 项目。

## 特性

- 🎥 **多协议播放** — WebRTC / FLV / HLS / RTMP
- 🕹️ **PTZ云台控制** — 8方向控制、变焦、调焦、预置位
- 📸 **截图 & 录像** — 一键截图、本地/服务端录像控制
- 🎨 **暗色模式** — `dark:` 前缀适配暗色主题
- 📦 **极简依赖** — 仅 peerDepend on Vue 3，无 Axios/Pinia 强制依赖
- 🔌 **回调式数据获取** — 通过 `dataProvider` 注入业务逻辑

## 安装

```bash
npm install @eagleeye/player
```

> 需要 TailwindCSS v4 支持组件样式（组件使用 Tailwind 工具类）。

如果需要 HLS 或 FLV 播放：
```bash
npm install hls.js flv.js
```

## 快速开始

```vue
<template>
  <EagleEyePlayer
    :channel-id="1"
    channel-name="大门监控"
    :data-provider="myDataProvider"
    @error="onError"
    @snapshot="onSnapshot"
  />
</template>

<script setup lang="ts">
import { EagleEyePlayer } from '@eagleeye/player'
import type { DataProvider } from '@eagleeye/player'
import axios from 'axios'

const api = axios.create({ baseURL: '/api' })

const myDataProvider: DataProvider = {
  async getStreamURL(channelId, protocol) {
    const { data } = await api.get(`/channels/${channelId}/stream`, { params: { protocol } })
    return data
  },
  async sendPTZCommand(channelId, command) {
    await api.post(`/channels/${channelId}/ptz`, command)
  },
  async takeSnapshot(channelId) {
    const { data } = await api.post(`/channels/${channelId}/snapshot`)
    return data
  },
}

function onError(err: string) { console.error('视频错误:', err) }
function onSnapshot(dataUrl: string) {
  const link = document.createElement('a')
  link.href = dataUrl
  link.download = 'snapshot.jpg'
  link.click()
}
</script>
```

## 从零接入（无后端）

如果只是想集成播放器编辑现有 RTSP/HTTP-FLV 流：

```vue
<template>
  <EagleEyePlayer
    stream-url="https://your-server/live/stream.flv"
    protocol="flv"
    channel-name="测试摄像头"
  />
</template>

<script setup lang="ts">
import { EagleEyePlayer } from '@eagleeye/player'
</script>
```

## 完整接入 EagleEye 后端

配合 EagleEye 完整系统使用时，推荐创建标准 DataProvider：

```ts
// providers/eagleeye.ts
import type { DataProvider } from '@eagleeye/player'
import { getStreamURL, sendDirection, callPreset, savePreset, getPresets } from '@/api/ptz'
import { takeSnapshot, startRecord, stopRecord } from '@/api/channel'

export const eagleeyeProvider: DataProvider = {
  getStreamURL: async (id, proto) => {
    const res = await getStreamURL(id, proto)
    return { play_url: (res as any)?.play_url || (res as any)?.url }
  },
  sendPTZCommand: async (id, cmd) => {
    await sendDirection(id, cmd)
  },
  getPresets: async (id) => {
    const res = await getPresets(id)
    return (res as any)?.list || res || []
  },
  savePreset: async (id, preset) => {
    await savePreset(id, preset)
  },
  takeSnapshot: async (id) => {
    await takeSnapshot(id)
    return { snapshot_url: '', timestamp: new Date().toISOString() }
  },
  startRecord: async (id) => { await startRecord(id) },
  stopRecord: async (id) => { await stopRecord(id) },
}
```

## Props

| 属性 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| channelId | `number` | 0 | 通道ID，传给 dataProvider |
| channelName | `string` | `''` | 视频标题 |
| streamUrl | `string` | `''` | 直接指定流地址（跳过 dataProvider） |
| protocol | `'webrtc'\|'flv'\|'hls'\|'rtmp'` | `'flv'` | 播放协议 |
| ptzEnabled | `boolean` | `false` | 是否显示云台按钮 |
| autoPlay | `boolean` | `true` | 自动播放 |
| muted | `boolean` | `true` | 静音 |
| showControls | `boolean` | `true` | 显示控制栏 |
| showOverlay | `boolean` | `true` | 显示检测框叠加层 |
| dataProvider | `DataProvider` | `{}` | 数据获取回调对象 |

## DataProvider 接口

```ts
interface DataProvider {
  getStreamURL?: (channelId: number, protocol: StreamProtocol) => Promise<{ play_url: string }>
  takeSnapshot?: (channelId: number) => Promise<{ snapshot_url: string; timestamp: string }>
  sendPTZCommand?: (channelId: number, cmd: PTZCommand) => Promise<void>
  startRecord?: (channelId: number) => Promise<void>
  stopRecord?: (channelId: number) => Promise<void>
  getPresets?: (channelId: number) => Promise<{ preset_no: number; name: string }[]>
  savePreset?: (channelId: number, preset: { preset_no: number; name: string }) => Promise<void>
}
```

> 所有方法都是可选的。未提供的方法对应功能将不可用。

## Events

| 事件 | 参数 | 说明 |
|------|------|------|
| `snapshot` | `dataUrl: string` | 截图完成，返回 base64 |
| `record-start` | — | 开始录制 |
| `record-stop` | — | 停止录制 |
| `error` | `error: string` | 播放错误 |
| `ptz-command` | `command: PTZCommand` | PTZ操作事件 |
| `loaded` | — | 视频加载完成 |

## Exposed 方法

通过 `ref` 获取组件实例可调用：

```ts
const playerRef = ref<InstanceType<typeof EagleEyePlayer>>()
playerRef.value?.reconnect()      // 重新连接
playerRef.value?.handleSnapshot() // 截图
playerRef.value?.toggleRecord()   // 切换录制
playerRef.value?.toggleFullscreen() // 全屏
```

## 依赖说明

| 依赖 | 类型 | 用途 |
|------|------|------|
| Vue 3.4+ | peer | 框架 |
| hls.js | optional | HLS协议播放 |
| flv.js | optional | FLV协议播放 |
| TailwindCSS 4 | 需使用者配置 | 样式系统 |

## 许可证

MIT
