<template>
  <div :class="['video-player relative bg-black rounded-md overflow-hidden', isFullscreen ? 'fixed inset-0 z-50 rounded-none' : '']">
    <div ref="containerRef" class="relative w-full aspect-video">
      <div v-if="loading" class="absolute inset-0 flex flex-col items-center justify-center gap-2 text-white/70">
        <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary/30 border-t-primary"></div>
        <p class="text-xs">连接中...</p>
      </div>

      <div v-if="error" class="absolute inset-0 flex flex-col items-center justify-center gap-3 text-white">
        <AlertCircle :size="36" class="text-red-400" />
        <p class="text-xs">{{ error }}</p>
        <button class="rounded-md bg-primary px-3 py-1.5 text-xs font-medium text-white hover:bg-primary-dark" @click="reconnect">重新连接</button>
      </div>

      <video
        v-show="!loading && !error"
        ref="videoRef"
        class="w-full h-full object-contain"
        autoplay muted playsinline
        @loadedmetadata="onLoaded"
        @error="onError"
      ></video>

      <canvas v-if="showOverlay" ref="canvasRef" class="absolute inset-0 w-full h-full pointer-events-none"></canvas>

      <div class="absolute top-0 left-0 right-0 flex items-center justify-between px-3 py-2 bg-gradient-to-b from-black/60 to-transparent z-10">
        <span class="text-xs font-medium text-white">{{ channelName }}</span>
        <div class="flex items-center gap-1.5">
          <span v-if="isRecording" class="flex items-center gap-1 rounded-full bg-red-500 px-1.5 py-0.5 text-[11px] font-medium text-white animate-pulse">
            <Circle :size="6" /> REC
          </span>
          <button class="flex h-7 w-7 items-center justify-center rounded bg-white/15 text-white hover:bg-white/25" @click="toggleRecord" :title="isRecording ? '停止录制' : '开始录制'">
            <Video :size="14" />
          </button>
          <button class="flex h-7 w-7 items-center justify-center rounded bg-white/15 text-white hover:bg-white/25" @click="handleSnapshot" title="截图">
            <Camera :size="14" />
          </button>
          <button class="flex h-7 w-7 items-center justify-center rounded bg-white/15 text-white hover:bg-white/25" @click="toggleFullscreen" title="全屏">
            <Maximize2 :size="14" />
          </button>
        </div>
      </div>

      <div class="absolute bottom-0 left-0 right-0 flex items-center justify-between px-3 py-2 bg-gradient-to-t from-black/60 to-transparent z-10">
        <div class="flex items-center gap-2">
          <button class="flex h-7 w-7 items-center justify-center rounded bg-white/10 text-white hover:bg-white/20" @click="togglePlay" :title="isPlaying ? '暂停' : '播放'">
            <Pause v-if="isPlaying" :size="14" />
            <Play v-else :size="14" />
          </button>
          <select v-model="currentProtocol" class="rounded bg-white/15 text-[11px] text-white outline-none" @change="changeProtocol">
            <option value="webrtc" class="bg-slate-900">WebRTC</option>
            <option value="flv" class="bg-slate-900">FLV</option>
            <option value="hls" class="bg-slate-900">HLS</option>
          </select>
        </div>
        <div class="flex items-center gap-2">
          <span class="font-mono text-[11px] text-white/70 tabular-nums">{{ currentTime }}</span>
          <button :class="['flex h-7 w-7 items-center justify-center rounded text-white', showOverlay ? 'bg-primary/60' : 'bg-white/10 hover:bg-white/20']" @click="toggleOverlay" title="检测框">
            <BoxSelect :size="14" />
          </button>
          <button v-if="ptzEnabled" :class="['flex h-7 w-7 items-center justify-center rounded text-white', showPtz ? 'bg-primary/60' : 'bg-white/10 hover:bg-white/20']" @click="showPtz = !showPtz" title="云台控制">
            <Move :size="14" />
          </button>
        </div>
      </div>
    </div>

    <PtzControl v-if="showPtz && ptzEnabled" :channel-id="channelId" @command="$emit('ptz-command', $event)" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { AlertCircle, Circle, Video, Camera, Maximize2, Pause, Play, BoxSelect, Move } from 'lucide-vue-next'
import PtzControl from './PtzControl.vue'
import { getStreamURL, takeSnapshot as takeSnapshotApi } from '@/api/channel'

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
  channelName: '',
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
const canvasRef = ref<HTMLCanvasElement | null>(null)

const loading = ref(true)
const error = ref('')
const isPlaying = ref(true)
const isRecording = ref(false)
const isFullscreen = ref(false)
const showOverlay = ref(true)
const showPtz = defineModel<boolean>('showPtz', { default: false })
const currentProtocol = ref(props.protocol)
const currentTime = ref('00:00:00')

let timeInterval: ReturnType<typeof setInterval> | null = null

function updateTime() {
  const now = new Date()
  currentTime.value = [now.getHours(), now.getMinutes(), now.getSeconds()].map(v => String(v).padStart(2, '0')).join(':')
}

onMounted(() => { if (props.autoPlay) loadStream(); timeInterval = setInterval(updateTime, 1000) })
onUnmounted(() => { if (timeInterval) clearInterval(timeInterval); if (videoRef.value) videoRef.value.src = '' })

async function loadStream() {
  loading.value = true
  error.value = ''
  try {
    let playUrl = props.streamUrl
    if (!playUrl && props.channelId) {
      const data = await getStreamURL(props.channelId, currentProtocol.value) as any
      playUrl = data?.play_url
    }
    if (playUrl) {
      setVideoSource(playUrl)
    } else {
      setError('获取视频地址失败')
    }
  } catch {
    setError('网络连接失败')
  }
}

function setVideoSource(url: string) {
  if (!videoRef.value) return
  if (currentProtocol.value === 'hls' && typeof (window as any).Hls !== 'undefined') {
    const hls = new (window as any).Hls()
    hls.loadSource(url)
    hls.attachMedia(videoRef.value)
  } else if (currentProtocol.value === 'flv' && typeof (window as any).flvjs !== 'undefined') {
    const player = (window as any).flvjs.createPlayer({ type: 'flv', url, isLive: true })
    player.attachMediaElement(videoRef.value)
    player.load()
  } else {
    videoRef.value.src = url
  }
}

function onLoaded() { loading.value = false }
function onError() { setError('视频加载失败') }
function setError(msg: string) { error.value = msg; loading.value = false; emit('error', msg) }
function reconnect() { loadStream() }
function togglePlay() { if (!videoRef.value) return; isPlaying.value ? videoRef.value.pause() : videoRef.value.play(); isPlaying.value = !isPlaying.value }
function toggleRecord() { isRecording.value ? emit('record-stop') : emit('record-start'); isRecording.value = !isRecording.value }

async function handleSnapshot() {
  if (!videoRef.value) return
  const c = document.createElement('canvas')
  c.width = videoRef.value.videoWidth
  c.height = videoRef.value.videoHeight
  c.getContext('2d')!.drawImage(videoRef.value, 0, 0)
  emit('snapshot', c.toDataURL('image/jpeg', 0.9))
  if (props.channelId) { try { await takeSnapshotApi(props.channelId) } catch {} }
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

function changeProtocol() { loadStream() }
function toggleOverlay() { showOverlay.value = !showOverlay.value }

defineExpose({ reconnect, handleSnapshot, toggleRecord, canvasRef })
</script>
