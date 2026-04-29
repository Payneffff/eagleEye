<template>
  <div class="video-player" :class="{ 'fullscreen': isFullscreen }">
    <!-- 视频区域 -->
    <div class="video-container" ref="containerRef">
      <!-- 加载状态 -->
      <div v-if="loading" class="video-loading">
        <div class="spinner"></div>
        <p>正在连接视频流...</p>
      </div>

      <!-- 错误状态 -->
      <div v-if="error" class="video-error">
        <AlertCircle :size="48" />
        <p>{{ error }}</p>
        <button class="btn-primary" @click="reconnect">重新连接</button>
      </div>

      <!-- 视频元素 -->
      <video
        v-show="!loading && !error"
        ref="videoRef"
        class="video-element"
        autoplay
        muted
        playsinline
        @loadedmetadata="onLoaded"
        @error="onError"
      ></video>

      <!-- Canvas叠加层(用于绘制检测框) -->
      <canvas v-if="showOverlay" ref="canvasRef" class="overlay-canvas"></canvas>

      <!-- 顶部工具栏 -->
      <div class="toolbar-top">
        <span class="channel-name">{{ channelName }}</span>
        <div class="top-actions">
          <span v-if="isRecording" class="recording-badge">
            <Circle :size="8" />
            录制中
          </span>
          <button class="tool-btn" @click="toggleRecord" :title="isRecording ? '停止录制' : '开始录制'">
            <Video :size="16" />
          </button>
          <button class="tool-btn" @click="takeSnapshot" title="截图">
            <Camera :size="16" />
          </button>
          <button class="tool-btn" @click="togglePiP" title="画中画">
            <PictureInPicture2 :size="16" />
          </button>
          <button class="tool-btn" @click="toggleFullscreen" title="全屏">
            <Maximize2 :size="16" />
          </button>
        </div>
      </div>

      <!-- 底部控制栏 -->
      <div class="toolbar-bottom">
        <div class="left-controls">
          <button class="control-btn" @click="togglePlay" :title="isPlaying ? '暂停' : '播放'">
            <Pause v-if="isPlaying" :size="18" />
            <Play v-else :size="18" />
          </button>
          <select v-model="currentProtocol" class="protocol-select" @change="changeProtocol">
            <option value="webrtc">WebRTC</option>
            <option value="flv">FLV</option>
            <option value="hls">HLS</option>
          </select>
        </div>
        <div class="right-controls">
          <span class="time-display">{{ currentTime }}</span>
          <button class="control-btn" @click="toggleOverlay" :class="{ active: showOverlay }" title="显示/隐藏检测框">
            <BoxSelect :size="18" />
          </button>
          <button v-if="ptzEnabled" class="control-btn" @click="$emit('toggle-ptz')" :class="{ active: showPtz }" title="云台控制">
            <Move :size="18" />
          </button>
        </div>
      </div>
    </div>

    <!-- PTZ控制面板 (内嵌) -->
    <PtzControl
      v-if="showPtz && ptzEnabled"
      :channel-id="channelId"
      @command="handlePtzCommand"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import {
  AlertCircle, Circle, Video, Camera, PictureInWindow2,
  Maximize2, Pause, Play, BoxSelect, Move
} from 'lucide-vue-next'
import PtzControl from './PtzControl.vue'

interface Props {
  channelId?: number
  channelName?: string
  streamUrl?: string
  protocol?: string
  ptzEnabled?: boolean
  autoPlay?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  channelId: 0,
  channelName: '视频通道',
  streamUrl: '',
  protocol: 'flv',
  ptzEnabled: false,
  autoPlay: true
})

const emit = defineEmits<{
  (e: 'snapshot', dataUrl: string): void
  (e: 'record-start'): void
  (e: 'record-stop'): void
  (e: 'error', error: string): void
  (e: 'toggle-ptz'): void
  (e: 'ptz-command', command: any): void
}>()

const containerRef = ref<HTMLDivElement>()
const videoRef = ref<HTMLVideoElement>()
const canvasRef = ref<HTMLCanvasElement>()

const loading = ref(true)
const error = ref('')
const isPlaying = ref(true)
const isRecording = ref(false)
const isFullscreen = ref(false)
const showOverlay = ref(true)
const showPtz = ref(false)
const currentProtocol = ref(props.protocol)
const currentTime = ref('00:00:00')

let timeInterval: ReturnType<typeof setInterval> | null = null

onMounted(() => {
  if (props.autoPlay) {
    loadStream()
  }
  startTimer()
})

onUnmounted(() => {
  stopTimer()
  if (videoRef.value) {
    videoRef.value.src = ''
  }
})

function loadStream() {
  loading.value = true
  error.value = ''

  const url = props.streamUrl || `/api/v1/channels/${props.channelId}/stream-url?protocol=${currentProtocol.value}`

  fetch(url, {
    headers: { Authorization: `Bearer ${localStorage.getItem('token')}` }
  })
    .then(res => res.json())
    .then(data => {
      if (data.code === 200 && data.data?.play_url) {
        setVideoSource(data.data.play_url)
      } else {
        setError('获取视频地址失败')
      }
    })
    .catch(() => setError('网络连接失败'))
}

function setVideoSource(url: string) {
  if (!videoRef.value) return

  if (currentProtocol.value === 'hls') {
    if ((window as any).Hls) {
      const hls = new (window as any).Hls()
      hls.loadSource(url)
      hls.attachMedia(videoRef.value)
    } else {
      videoRef.value.src = url
    }
  } else if (currentProtocol.value === 'flv') {
    if ((window as any).flvjs) {
      const flvPlayer = (window as any).flvjs.createPlayer({
        type: 'flv',
        url: url,
        isLive: true
      })
      flvPlayer.attachMediaElement(videoRef.value)
      flvPlayer.load()
    } else {
      videoRef.value.src = url
    }
  } else {
    videoRef.value.src = url
  }
}

function onLoaded() {
  loading.value = false
  resizeCanvas()
}

function onError() {
  setError('视频加载失败，请检查设备连接')
}

function setError(msg: string) {
  error.value = msg
  loading.value = false
  emit('error', msg)
}

function reconnect() {
  loadStream()
}

function togglePlay() {
  if (!videoRef.value) return
  if (isPlaying.value) {
    videoRef.value.pause()
  } else {
    videoRef.value.play()
  }
  isPlaying.value = !isPlaying.value
}

async function toggleRecord() {
  if (isRecording.value) {
    emit('record-stop')
    isRecording.value = false
  } else {
    emit('record-start')
    isRecording.value = true
  }
}

function takeSnapshot() {
  if (!videoRef.value || !canvasRef.value) return

  const canvas = document.createElement('canvas')
  canvas.width = videoRef.value.videoWidth
  canvas.height = videoRef.value.videoHeight
  const ctx = canvas.getContext('2d')!
  ctx.drawImage(videoRef.value, 0, 0)

  const dataUrl = canvas.toDataURL('image/jpeg', 0.9)
  emit('snapshot', dataUrl)
}

async function togglePiP() {
  try {
    if (document.pictureInPictureElement) {
      await document.exitPictureInPicture()
    } else if (videoRef.value) {
      await videoRef.value.requestPictureInPicture()
    }
  } catch (e) {
    console.error('PiP failed:', e)
  }
}

async function toggleFullscreen() {
  if (!containerRef.value) return

  if (document.fullscreenElement) {
    await document.exitFullscreen()
    isFullscreen.value = false
  } else {
    await containerRef.value.requestFullscreen()
    isFullscreen.value = true
  }
}

function changeProtocol() {
  loadStream()
}

function toggleOverlay() {
  showOverlay.value = !showOverlay.value
}

function resizeCanvas() {
  if (!canvasRef.value || !videoRef.value) return
  canvasRef.value.width = videoRef.value.videoWidth || 1920
  canvasRef.value.height = videoRef.value.videoHeight || 1080
}

function startTimer() {
  timeInterval = setInterval(() => {
    const now = new Date()
    currentTime.value =
      String(now.getHours()).padStart(2, '0') + ':' +
      String(now.getMinutes()).padStart(2, '0') + ':' +
      String(now.getSeconds()).padStart(2, '0')
  }, 1000)
}

function stopTimer() {
  if (timeInterval) {
    clearInterval(timeInterval)
    timeInterval = null
  }
}

function handlePtzCommand(command: any) {
  emit('ptz-command', command)
}

defineExpose({ reconnect, takeSnapshot, toggleRecord })
</script>

<style scoped>
.video-player {
  position: relative;
  background: #000;
  border-radius: 12px;
  overflow: hidden;
}

.video-container {
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  background: #1a1a2e;
}

.video-player.fullscreen {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  z-index: 9999;
  border-radius: 0;
}

.video-player.fullscreen .video-container {
  height: 100vh;
  aspect-ratio: unset;
}

.video-element {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.overlay-canvas {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}

.video-loading,
.video-error {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: #fff;
}

.spinner {
  width: 40px;
  height: 40px;
  border: 3px solid rgba(255, 255, 255, 0.3);
  border-top-color: #667eea;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
  margin: 0 auto 16px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.video-error p {
  margin: 12px 0 20px;
  color: #ccc;
}

.toolbar-top {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background: linear-gradient(to bottom, rgba(0, 0, 0, 0.7), transparent);
  color: #fff;
  z-index: 10;
}

.channel-name {
  font-size: 14px;
  font-weight: 500;
  text-shadow: 0 1px 4px rgba(0, 0, 0, 0.5);
}

.top-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.recording-badge {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  background: rgba(255, 77, 79, 0.9);
  border-radius: 4px;
  font-size: 12px;
  animation: pulse-recording 1.5s ease-in-out infinite;
}

@keyframes pulse-recording {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.tool-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  background: rgba(255, 255, 255, 0.15);
  border: none;
  border-radius: 6px;
  color: #fff;
  cursor: pointer;
  transition: all 0.2s;
}

.tool-btn:hover {
  background: rgba(255, 255, 255, 0.25);
}

.toolbar-bottom {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 16px;
  background: linear-gradient(to top, rgba(0, 0, 0, 0.75), transparent);
  z-index: 10;
}

.left-controls,
.right-controls {
  display: flex;
  align-items: center;
  gap: 10px;
}

.control-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  background: rgba(255, 255, 255, 0.1);
  border: none;
  border-radius: 6px;
  color: #fff;
  cursor: pointer;
  transition: all 0.2s;
}

.control-btn:hover,
.control-btn.active {
  background: rgba(102, 126, 234, 0.5);
}

.protocol-select {
  padding: 4px 8px;
  background: rgba(255, 255, 255, 0.15);
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 4px;
  color: #fff;
  font-size: 12px;
  outline: none;
}

.protocol-select option {
  background: #333;
  color: #fff;
}

.time-display {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.8);
  font-variant-numeric: tabular-nums;
}
</style>
