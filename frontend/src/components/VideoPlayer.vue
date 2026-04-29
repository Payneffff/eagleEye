<template>
  <div :class="['video-player relative bg-black rounded-xl overflow-hidden', isFullscreen ? 'fixed inset-0 z-50 rounded-none' : '']">
    <div ref="containerRef" class="relative w-full aspect-video">
      <div v-if="loading" class="absolute inset-0 flex flex-col items-center justify-center gap-3 text-white/80">
        <div class="h-10 w-10 animate-spin rounded-full border-4 border-primary/30 border-t-primary"></div>
        <p class="text-sm">正在连接视频流...</p>
      </div>

      <div v-if="error" class="absolute inset-0 flex flex-col items-center justify-center gap-4 text-white">
        <AlertCircle :size="48" class="text-red-400" />
        <p class="text-sm">{{ error }}</p>
        <button class="rounded-lg bg-primary px-4 py-2 text-sm font-medium hover:bg-primary-dark transition-colors" @click="reconnect">重新连接</button>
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

      <div class="absolute top-0 left-0 right-0 flex items-center justify-between p-3 bg-gradient-to-b from-black/70 to-transparent z-10">
        <span class="text-sm font-medium text-white drop-shadow">{{ channelName }}</span>
        <div class="flex items-center gap-2">
          <span v-if="isRecording" class="flex items-center gap-1.5 rounded-full bg-red-500 px-2 py-0.5 text-xs font-medium text-white animate-pulse">
            <Circle :size="8" /> 录制中
          </span>
          <button class="flex h-8 w-8 items-center justify-center rounded-lg bg-white/15 text-white transition-colors hover:bg-white/25" @click="toggleRecord" :title="isRecording ? '停止录制' : '开始录制'">
            <Video :size="16" />
          </button>
          <button class="flex h-8 w-8 items-center justify-center rounded-lg bg-white/15 text-white transition-colors hover:bg-white/25" @click="takeSnapshot" title="截图">
            <Camera :size="16" />
          </button>
          <button class="flex h-8 w-8 items-center justify-center rounded-lg bg-white/15 text-white transition-colors hover:bg-white/25" @click="toggleFullscreen" title="全屏">
            <Maximize2 :size="16" />
          </button>
        </div>
      </div>

      <div class="absolute bottom-0 left-0 right-0 flex items-center justify-between p-3 bg-gradient-to-t from-black/75 to-transparent z-10">
        <div class="flex items-center gap-3">
          <button class="flex h-9 w-9 items-center justify-center rounded-lg bg-white/10 text-white transition-colors hover:bg-white/20" @click="togglePlay" :title="isPlaying ? '暂停' : '播放'">
            <Pause v-if="isPlaying" :size="18" />
            <Play v-else :size="18" />
          </button>
          <select v-model="currentProtocol" class="rounded-md bg-white/15 border-0 text-xs text-white outline-none cursor-pointer" @change="changeProtocol">
            <option value="webrtc" class="bg-gray-900">WebRTC</option>
            <option value="flv" class="bg-gray-900">FLV</option>
            <option value="hls" class="bg-gray-900">HLS</option>
          </select>
        </div>
        <div class="flex items-center gap-3">
          <span class="font-mono text-xs text-white/80 tabular-nums">{{ currentTime }}</span>
          <button :class="['flex h-9 w-9 items-center justify-center rounded-lg text-white transition-colors', showOverlay ? 'bg-primary/50' : 'bg-white/10 hover:bg-white/20']" @click="toggleOverlay" title="检测框">
            <BoxSelect :size="18" />
          </button>
          <button v-if="ptzEnabled" :class="['flex h-9 w-9 items-center justify-center rounded-lg text-white transition-colors', showPtz ? 'bg-primary/50' : 'bg-white/10 hover:bg-white/20']" @click="$emit('toggle-ptz')" title="云台控制">
            <Move :size="18" />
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

function updateTime() {
  const now = new Date()
  currentTime.value = [now.getHours(), now.getMinutes(), now.getSeconds()].map(v => String(v).padStart(2, '0')).join(':')
}

onMounted(() => { if (props.autoPlay) loadStream(); timeInterval = setInterval(updateTime, 1000) })
onUnmounted(() => { if (timeInterval) clearInterval(timeInterval); if (videoRef.value) videoRef.value.src = '' })

async function loadStream() {
  loading.value = true; error.value = ''
  try {
    const url = props.streamUrl || `/api/v1/channels/${props.channelId}/stream-url?protocol=${currentProtocol.value}`
    const res = await fetch(url, { headers: { Authorization: `Bearer ${localStorage.getItem('token')}` } })
    const data = await res.json()
    if (data.code === 200 && data.data?.play_url) setVideoSource(data.data.play_url)
    else setError('获取视频地址失败')
  } catch { setError('网络连接失败') }
}

function setVideoSource(url: string) {
  if (!videoRef.value) return
  if (currentProtocol.value === 'hls' && (window as any).Hls) {
    const hls = new (window as any).Hls(); hls.loadSource(url); hls.attachMediaElement(videoRef.value)
  } else if (currentProtocol.value === 'flv' && (window as any).flvjs) {
    const player = (window as any).flvjs.createPlayer({ type: 'flv', url, isLive: true }); player.attachMediaElement(videoRef.value); player.load()
  } else videoRef.value.src = url
}
function onLoaded() { loading.value = false }
function onError() { setError('视频加载失败，请检查设备连接') }
function setError(msg: string) { error.value = msg; loading.value = false; emit('error', msg) }
function reconnect() { loadStream() }
function togglePlay() { if (!videoRef.value) return; isPlaying.value ? videoRef.value.pause() : videoRef.value.play(); isPlaying.value = !isPlaying.value }
function toggleRecord() { isRecording.value ? emit('record-stop') : emit('record-start'); isRecording.value = !isRecording.value }
function takeSnapshot() { if (!videoRef.value || !canvasRef.value) return; const c = document.createElement('canvas'); c.width = videoRef.value.videoWidth; c.height = videoRef.value.videoHeight; c.getContext('2d')!.drawImage(videoRef.value, 0, 0); emit('snapshot', c.toDataURL('image/jpeg', 0.9)) }
async function togglePiP() { try { document.pictureInPictureElement ? await document.exitPictureInPicture() : await videoRef.value?.requestPictureInPicture() } catch {} }
async function toggleFullscreen() { if (!containerRef.value) return; document.fullscreenElement ? (await document.exitFullscreen(), isFullscreen.value = false) : (await containerRef.value.requestFullscreen(), isFullscreen.value = true) }
function changeProtocol() { loadStream() }
function toggleOverlay() { showOverlay.value = !showOverlay.value }

defineExpose({ reconnect, takeSnapshot, toggleRecord })
</script>
