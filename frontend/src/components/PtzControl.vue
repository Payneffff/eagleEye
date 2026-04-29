<template>
  <div class="mt-0 rounded-xl border bg-white p-5 shadow-lg">
    <div class="mb-4 flex items-center justify-between">
      <h4 class="text-sm font-semibold text-gray-900">云台控制</h4>
      <span v-if="status" :class="['rounded-full px-2 py-0.5 text-xs font-medium', status === 'ok' ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-600']">
        {{ statusText }}
      </span>
    </div>

    <div class="flex flex-col items-center gap-1">
      <button
        class="flex h-11 w-12 items-center justify-center rounded-xl bg-gradient-to-b from-gray-100 to-gray-200 text-gray-700 shadow-sm transition-all active:scale-95 active:from-primary active:to-secondary active:text-white active:shadow-md"
        @mousedown="startCommand('up')" @mouseup="stopCommand" @mouseleave="stopCommand"
        @touchstart.prevent="startCommand('up')" @touchend.prevent="stopCommand"
      >
        <ChevronUp :size="24" />
      </button>
      <div class="flex items-center gap-1">
        <button
          class="flex h-11 w-12 items-center justify-center rounded-xl bg-gradient-to-b from-gray-100 to-gray-200 text-gray-700 shadow-sm transition-all active:scale-95 active:from-primary active:to-secondary active:text-white active:shadow-md"
          @mousedown="startCommand('left')" @mouseup="stopCommand" @mouseleave="stopCommand"
          @touchstart.prevent="startCommand('left')" @touchend.prevent="stopCommand"
        >
          <ChevronLeft :size="24" />
        </button>
        <button
          class="flex h-10 w-10 items-center justify-center rounded-xl bg-red-50 text-red-500 shadow-sm transition-all hover:bg-red-100 active:scale-95"
          @click="sendCommand({ action: 'stop' })" title="停止"
        >
          <Square :size="14" />
        </button>
        <button
          class="flex h-11 w-12 items-center justify-center rounded-xl bg-gradient-to-b from-gray-100 to-gray-200 text-gray-700 shadow-sm transition-all active:scale-95 active:from-primary active:to-secondary active:text-white active:shadow-md"
          @mousedown="startCommand('right')" @mouseup="stopCommand" @mouseleave="stopCommand"
          @touchstart.prevent="startCommand('right')" @touchend.prevent="stopCommand"
        >
          <ChevronRight :size="24" />
        </button>
      </div>
      <button
        class="flex h-11 w-12 items-center justify-center rounded-xl bg-gradient-to-b from-gray-100 to-gray-200 text-gray-700 shadow-sm transition-all active:scale-95 active:from-primary active:to-secondary active:text-white active:shadow-md"
        @mousedown="startCommand('down')" @mouseup="stopCommand" @mouseleave="stopCommand"
        @touchstart.prevent="startCommand('down')" @touchend.prevent="stopCommand"
      >
        <ChevronDown :size="24" />
      </button>
    </div>

    <div class="mt-4 space-y-3">
      <div>
        <p class="mb-2 text-xs font-medium text-gray-500">变焦</p>
        <div class="flex items-center gap-2">
          <button class="flex h-9 w-9 items-center justify-center rounded-lg bg-gray-100 text-gray-600 transition-colors hover:bg-primary hover:text-white" @click="sendCommand({ action: 'zoom_in', speed: zoomSpeed })"><ZoomIn :size="18" /></button>
          <input v-model.number="zoomSpeed" type="range" min="1" max="10" class="h-1 flex-1 appearance-none rounded-full bg-gray-200 accent-primary" />
          <button class="flex h-9 w-9 items-center justify-center rounded-lg bg-gray-100 text-gray-600 transition-colors hover:bg-primary hover:text-white" @click="sendCommand({ action: 'zoom_out', speed: zoomSpeed })"><ZoomOut :size="18" /></button>
        </div>
      </div>

      <div>
        <p class="mb-2 text-xs font-medium text-gray-500">焦距</p>
        <div class="flex items-center gap-2">
          <button class="flex h-9 w-9 items-center justify-center rounded-lg bg-gray-100 text-gray-600 transition-colors hover:bg-primary hover:text-white" @click="sendCommand({ action: 'focus_near', speed: focusSpeed })"><MoveHorizontal :size="18" /></button>
          <input v-model.number="focusSpeed" type="range" min="1" max="10" class="h-1 flex-1 appearance-none rounded-full bg-gray-200 accent-primary" />
          <button class="flex h-9 w-9 items-center justify-center rounded-lg bg-gray-100 text-gray-600 transition-colors hover:bg-primary hover:text-white" @click="sendCommand({ action: 'focus_far', speed: focusSpeed })"><MoveHorizontal :size="18" style="transform: scaleX(-1)" /></button>
        </div>
      </div>
    </div>

    <div class="mt-4 border-t pt-4">
      <div class="mb-2 flex items-center justify-between">
        <p class="text-xs font-medium text-gray-500">预置位</p>
        <button class="flex h-6 w-6 items-center justify-center rounded-md bg-primary/10 text-primary transition-colors hover:bg-primary/20" @click="showAddPreset = true" title="添加预置位"><Plus :size="14" /></button>
      </div>
      <div class="flex flex-wrap gap-1.5">
        <button
          v-for="preset in presets" :key="preset.preset_no"
          class="inline-flex items-center gap-1.5 rounded-lg bg-gray-50 px-3 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:bg-blue-50 hover:text-primary"
          @click="callPreset(preset.preset_no)"
        >
          <MapPin :size="12" /> {{ preset.name }}
        </button>
        <span v-if="presets.length === 0" class="text-xs text-gray-400">暂无预置位</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ChevronUp, ChevronDown, ChevronLeft, ChevronRight, Square, ZoomIn, ZoomOut, MoveHorizontal, MapPin, Plus } from 'lucide-vue-next'

interface Props { channelId?: number }
const props = withDefaults(defineProps<Props>(), { channelId: 0 })
const emit = defineEmits<{ (e: 'command', command: any): void }>()

const status = ref('')
const statusText = ref('')
const zoomSpeed = ref(5)
const focusSpeed = ref(5)
const showAddPreset = ref(false)
const newPresetNo = ref(1)
const newPresetName = ref('')
let commandTimer: ReturnType<typeof setInterval> | null = null

interface Preset { preset_no: number; name: string }
const presets = ref<Preset[]>([
  { preset_no: 1, name: '大门口' },
  { preset_no: 2, name: '停车场入口' },
  { preset_no: 3, name: '仓库区域' },
])

function startCommand(direction: string) {
  const map: Record<string, string> = { up: 'up', down: 'down', left: 'left', right: 'right' }
  sendCommand({ action: map[direction], speed: 5 })
  commandTimer = setInterval(() => sendCommand({ action: map[direction], speed: 5 }), 200)
}
function stopCommand() {
  if (commandTimer) { clearInterval(commandTimer); commandTimer = null }
  sendCommand({ action: 'stop' })
}

async function sendCommand(cmd: any) {
  try {
    const res = await fetch(`/api/v1/channels/${props.channelId}/ptz/direction`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${localStorage.getItem('token')}` },
      body: JSON.stringify(cmd)
    })
    const data = await res.json()
    status.value = data.code === 200 ? 'ok' : 'error'
    statusText.value = data.code !== 200 ? (data.message || '操作失败') : ''
    setTimeout(() => { status.value = ''; statusText.value = '' }, 1500)
  } catch { status.value = 'error'; statusText.value = '网络错误'; setTimeout(() => { status.value = ''; statusText.value = '' }, 1500) }
  emit('command', cmd)
}

async function callPreset(no: number) {
  await fetch(`/api/v1/channels/${props.channelId}/ptz/presets/${no}/call`, { method: 'POST', headers: { Authorization: `Bearer ${localStorage.getItem('token')}` } })
  emit('command', { action: 'call_preset', preset_no: no })
}

async function savePreset() {
  if (!newPresetNo.value || !newPresetName.value) return
  await fetch(`/api/v1/channels/${props.channelId}/ptz/presets`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${localStorage.getItem('token')}` },
    body: JSON.stringify({ preset_no: newPresetNo.value, name: newPresetName.value })
  })
  presets.value.push({ preset_no: newPresetNo.value, name: newPresetName.value })
  showAddPreset.value = false; newPresetNo.value = presets.value.length + 1; newPresetName.value = ''
}
</script>
