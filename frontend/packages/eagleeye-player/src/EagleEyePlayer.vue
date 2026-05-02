<template>
  <div
    :class="[
      'ee-player group relative overflow-hidden rounded-lg bg-black',
      isFullscreen ? 'fixed inset-0 z-50 rounded-none' : ''
    ]"
  >
    <div ref="containerRef" class="relative w-full" :style="{ aspectRatio: aspectRatio }">
      <div v-if="loading" class="absolute inset-0 z-20 flex flex-col items-center justify-center gap-3 bg-black/80">
        <svg class="h-8 w-8 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10" stroke="rgba(102,126,234,0.3)" />
          <path d="M12 2a10 10 0 0 1 10 10" stroke="#667eea" stroke-linecap="round" />
        </svg>
        <span class="text-xs text-white/70">连接中...</span>
      </div>

      <div v-if="error" class="absolute inset-0 z-20 flex flex-col items-center justify-center gap-3 bg-black/90">
        <svg class="h-9 w-9 text-red-400" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10" />
          <path d="M12 8v4M12 16h.01" stroke-linecap="round" />
        </svg>
        <span class="text-xs text-white/80">{{ error }}</span>
        <button
          class="rounded-md bg-[#667eea] px-4 py-2 text-xs font-medium text-white hover:bg-[#5a6fd6] active:scale-95 transition-transform"
          @click="reconnect"
        >重新连接</button>
      </div>

      <video
        ref="videoRef"
        v-show="!loading && !error"
        :muted="muted"
        :autoplay="autoPlay"
        playsinline
        class="h-full w-full object-contain"
        @loadedmetadata="onLoaded"
        @error="onError"
      ></video>

      <canvas
        v-if="showOverlay"
        ref="canvasRef"
        class="pointer-events-none absolute inset-0 h-full w-full"
      ></canvas>

      <!-- 顶部工具栏 -->
      <div
        v-if="showControls"
        class="absolute left-0 right-0 top-0 z-10 flex items-center justify-between bg-gradient-to-b from-black/60 px-3 py-2 opacity-0 transition-opacity group-hover:opacity-100"
      >
        <span class="max-w-[60%] truncate text-xs font-medium text-white">{{ channelName || '实时监控' }}</span>
        <div class="flex items-center gap-1">
          <span
            v-if="isRecording"
            class="mr-1 flex items-center gap-1 rounded-full bg-red-500 px-2 py-0.5 text-[11px] font-medium text-white animate-pulse"
          >● REC</span>
          <ControlBtn @click="toggleRecord" :title="isRecording ? '停止录制' : '开始录制'">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="23 7 16 12 23 17 23 7"/><rect x="1" y="5" width="15" height="14" rx="2" ry="2"/></svg>
          </ControlBtn>
          <ControlBtn @click="handleSnapshot" title="截图">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M23 19a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4l2-3h6l2 3h4a2 2 0 0 1 2 2z"/><circle cx="12" cy="13" r="4"/></svg>
          </ControlBtn>
          <ControlBtn @click="toggleFullscreen" title="全屏">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M8 3H5a2 2 0 0 0-2 2v3m18 0V5a2 2 0 0 0-2-2h-3m0 18h3a2 2 0 0 0 2-2v-3M3 16v3a2 2 0 0 0 2 2h3"/></svg>
          </ControlBtn>
        </div>
      </div>

      <!-- 底部工具栏 -->
      <div
        v-if="showControls"
        class="absolute bottom-0 left-0 right-0 z-10 flex items-center justify-between bg-gradient-to-t from-black/60 px-3 py-2 opacity-0 transition-opacity group-hover:opacity-100"
      >
        <div class="flex items-center gap-2">
          <ControlBtn @click="togglePlay" :title="isPlaying ? '暂停' : '播放'">
            <svg v-if="isPlaying" class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
            <svg v-else class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="5 3 19 12 5 21 5 3"/></svg>
          </ControlBtn>
          <select
            v-if="protocols.length > 1"
            v-model="currentProtocol"
            class="rounded bg-white/15 px-1.5 py-0.5 text-[11px] text-white outline-none"
            @change="changeProtocol"
          >
            <option v-for="p in protocols" :key="p" :value="p" class="bg-gray-900">{{ p.toUpperCase() }}</option>
          </select>
        </div>
        <div class="flex items-center gap-2">
          <span class="font-mono text-[11px] text-white/70 tabular-nums">{{ currentTime }}</span>
          <ControlBtn :active="showOverlay" @click="toggleOverlay" title="检测框">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="18" height="18" rx="2"/><path d="M16 3v5a2 2 0 0 0 2 2h3" stroke-linecap="round"/></svg>
          </ControlBtn>
          <ControlBtn v-if="ptzEnabled" :active="showPtz" @click="showPtz = !showPtz" title="云台控制">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 9l-3 3 3 3M9 5l3-3 3 3M15 19l-3 3-3-3M19 9l3 3-3 3M2 12h2M12 2v2M22 12h-2M12 22v-2"/></svg>
          </ControlBtn>
        </div>
      </div>
    </div>

    <!-- PTZ控制面板 -->
    <PtzPanel
      v-if="showPtz && ptzEnabled"
      :channel-id="channelId"
      :data-provider="dataProvider"
      @command="handlePtzCommand"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import PtzPanel from './PtzPanel.vue'
import ControlBtn from './ControlBtn.vue'
import type { PlayerProps, PlayerEmits, PlayerExposed, DataProvider, StreamProtocol } from './types'

const props = withDefaults(defineProps<PlayerProps>(), {
  channelId: 0,
  channelName: '',
  streamUrl: '',
  protocol: 'flv' as StreamProtocol,
  ptzEnabled: false,
  autoPlay: true,
  muted: true,
  showControls: true,
  showOverlay: true,
  dataProvider: undefined,
})

const emit = defineEmits<PlayerEmits>()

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
const aspectRatio = ref('16 / 9')

const protocols = ref<StreamProtocol[]>(['flv', 'webrtc', 'hls'])

let timeTimer: ReturnType<typeof setInterval> | null = null

const updateTime = () => { const d = new Date(); currentTime.value = [d.getHours(), d.getMinutes(), d.getSeconds()].map(v => String(v).padStart(2, '0')).join(':') }

onMounted(() => { if (props.autoPlay) loadStream(); timeTimer = setInterval(updateTime, 1000) })
onUnmounted(() => { if (timeTimer) clearInterval(timeTimer); cleanup() })

const dp = computed<DataProvider>(() => props.dataProvider || ({} as DataProvider))

function cleanup() { if (videoRef.value) { videoRef.value.pause(); videoRef.value.removeAttribute('src'); videoRef.value.load() } }

async function loadStream() {
  loading.value = true; error.value = ''
  try {
    let url = props.streamUrl
    if (!url && props.channelId && dp.value.getStreamURL) {
      try { const res = await dp.value.getStreamURL(props.channelId, currentProtocol.value); url = res?.play_url } catch {}
    }

    if (!url && props.channelId && dp.value.getStreamURL) {
      try {
        const fallbackUrl = await dp.value.getStreamURL(props.channelId, 'rtsp')
        url = (fallbackUrl as any)?.play_url
      } catch {}
    }

    if (!url) url = props.streamUrl
    if (!url) setError('视频流地址获取失败'); return
    setVideoSource(url)
  } catch { setError('网络连接失败') }
}

function setVideoSource(url: string) {
  if (!videoRef.value) return
  const win = window as any
  const proto = currentProtocol.value

  if (proto === 'hls' && win.Hls) {
    const hls = new win.Hls(); hls.loadSource(url); hls.attachMedia(videoRef.value)
  } else if (proto === 'flv' && win.flvjs) {
    const p = win.flvjs.createPlayer({ type: 'flv', url, isLive: true }); p.attachMediaElement(videoRef.value); p.load()
  } else { videoRef.value.src = url }
}

function onLoaded() { loading.value = false; emit('loaded') }
function onError() { setError('视频加载失败') }
function setError(msg: string) { error.value = msg; loading.value = false; emit('error', msg) }
function reconnect() { loadStream() }
function togglePlay() { if (!videoRef.value) return; isPlaying.value ? videoRef.value.pause() : videoRef.value.play(); isPlaying.value = !isPlaying.value }
function toggleRecord() { isRecording.value ? emit('record-stop') : emit('record-start'); isRecording.value = !isRecording.value }

async function handleSnapshot() {
  if (!videoRef.value) return
  const c = document.createElement('canvas'); c.width = videoRef.value.videoWidth; c.height = videoRef.value.videoHeight
  c.getContext('2d')!.drawImage(videoRef.value, 0, 0); emit('snapshot', c.toDataURL('image/jpeg', 0.9))
  if (props.channelId && dp.value.takeSnapshot) { try { await dp.value.takeSnapshot(props.channelId) } catch {} }
}

async function toggleFullscreen() {
  if (!containerRef.value) return
  if (document.fullscreenElement) { await document.exitFullscreen(); isFullscreen.value = false }
  else { await containerRef.value.requestFullscreen(); isFullscreen.value = true }
}

function changeProtocol() { loadStream() }
function toggleOverlay() { showOverlay.value = !showOverlay.value }
function handlePtzCommand(cmd: any) { emit('ptz-command', cmd) }

defineExpose<PlayerExposed>({ reconnect, handleSnapshot, toggleRecord, toggleFullscreen, videoElement: videoRef.value })
</script>
