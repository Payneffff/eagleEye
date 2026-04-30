<template>
  <div class="rounded-lg border border-slate-200 bg-white p-4">
    <div class="mb-3 flex items-center justify-between">
      <h4 class="text-xs font-medium text-slate-900">云台控制</h4>
      <span v-if="status" :class="['rounded-full px-1.5 py-0.5 text-[11px] font-medium', status === 'ok' ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-600']">
        {{ statusText }}
      </span>
    </div>

    <div class="flex flex-col items-center gap-1">
      <div class="flex gap-1">
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('left_up')" @mouseup="stopCommand" @mouseleave="stopCommand">
          <ChevronUp :size="14" class="-rotate-45" />
        </button>
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('up')" @mouseup="stopCommand" @mouseleave="stopCommand" @touchstart.prevent="startCommand('up')" @touchend.prevent="stopCommand">
          <ChevronUp :size="18" />
        </button>
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('right_up')" @mouseup="stopCommand" @mouseleave="stopCommand">
          <ChevronUp :size="14" class="rotate-45" />
        </button>
      </div>
      <div class="flex items-center gap-1">
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('left')" @mouseup="stopCommand" @mouseleave="stopCommand" @touchstart.prevent="startCommand('left')" @touchend.prevent="stopCommand">
          <ChevronLeft :size="18" />
        </button>
        <button class="flex h-9 w-9 items-center justify-center rounded-md bg-red-50 text-red-500 hover:bg-red-100 active:scale-95" @click="sendCommand({ action: 'stop' })" title="停止">
          <Square :size="12" />
        </button>
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('right')" @mouseup="stopCommand" @mouseleave="stopCommand" @touchstart.prevent="startCommand('right')" @touchend.prevent="stopCommand">
          <ChevronRight :size="18" />
        </button>
      </div>
      <div class="flex gap-1">
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('left_down')" @mouseup="stopCommand" @mouseleave="stopCommand">
          <ChevronDown :size="14" class="-rotate-45" />
        </button>
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('down')" @mouseup="stopCommand" @mouseleave="stopCommand" @touchstart.prevent="startCommand('down')" @touchend.prevent="stopCommand">
          <ChevronDown :size="18" />
        </button>
        <button class="flex h-10 w-10 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white active:scale-95" @mousedown="startCommand('right_down')" @mouseup="stopCommand" @mouseleave="stopCommand">
          <ChevronDown :size="14" class="rotate-45" />
        </button>
      </div>
    </div>

    <div class="mt-3 space-y-2.5">
      <div>
        <p class="mb-1.5 text-[11px] font-medium text-slate-500">变焦</p>
        <div class="flex items-center gap-2">
          <button class="flex h-8 w-8 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white" @click="sendCommand({ action: 'zoom_in', speed: zoomSpeed })"><ZoomIn :size="14" /></button>
          <input v-model.number="zoomSpeed" type="range" min="1" max="10" class="h-1 flex-1 appearance-none rounded-full bg-slate-200 accent-primary" />
          <button class="flex h-8 w-8 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white" @click="sendCommand({ action: 'zoom_out', speed: zoomSpeed })"><ZoomOut :size="14" /></button>
        </div>
      </div>
      <div>
        <p class="mb-1.5 text-[11px] font-medium text-slate-500">焦距</p>
        <div class="flex items-center gap-2">
          <button class="flex h-8 w-8 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white" @click="sendCommand({ action: 'focus_near', speed: focusSpeed })"><MoveHorizontal :size="14" /></button>
          <input v-model.number="focusSpeed" type="range" min="1" max="10" class="h-1 flex-1 appearance-none rounded-full bg-slate-200 accent-primary" />
          <button class="flex h-8 w-8 items-center justify-center rounded-md bg-slate-50 text-slate-600 hover:bg-primary hover:text-white" @click="sendCommand({ action: 'focus_far', speed: focusSpeed })"><MoveHorizontal :size="14" class="-scale-x-100" /></button>
        </div>
      </div>
    </div>

    <div class="mt-3 border-t border-slate-100 pt-3">
      <div class="mb-1.5 flex items-center justify-between">
        <p class="text-[11px] font-medium text-slate-500">预置位</p>
        <button class="flex h-5 w-5 items-center justify-center rounded text-primary hover:bg-primary/10" @click="showAddPreset = true" title="添加预置位"><Plus :size="12" /></button>
      </div>
      <div class="flex flex-wrap gap-1">
        <button
          v-for="preset in presets" :key="preset.preset_no"
          class="rounded-md bg-slate-50 px-2 py-1 text-[11px] font-medium text-slate-600 hover:bg-primary/5 hover:text-primary"
          @click="callPreset(preset.preset_no)"
        >
          <MapPin :size="10" class="mr-0.5 inline" /> {{ preset.name }}
        </button>
        <span v-if="presets.length === 0" class="text-[11px] text-slate-400">暂无预置位</span>
      </div>
    </div>

    <div v-if="showAddPreset" class="mt-2 rounded-md border border-slate-200 bg-slate-50 p-2.5">
      <div class="flex items-center gap-1.5">
        <input v-model.number="newPresetNo" type="number" min="1" placeholder="编号" class="w-14 rounded border border-slate-200 px-1.5 py-1 text-xs outline-none" />
        <input v-model="newPresetName" type="text" placeholder="名称" class="flex-1 rounded border border-slate-200 px-1.5 py-1 text-xs outline-none" />
        <button class="rounded bg-primary px-2 py-1 text-xs text-white" @click="savePreset">保存</button>
        <button class="rounded bg-slate-200 px-2 py-1 text-xs text-slate-600" @click="showAddPreset = false">取消</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ChevronUp, ChevronDown, ChevronLeft, ChevronRight, Square, ZoomIn, ZoomOut, MoveHorizontal, MapPin, Plus } from 'lucide-vue-next'
import { getPresets, sendDirection, callPreset as callPresetApi, savePreset as savePresetApi } from '@/api/ptz'
import { PTZ_DEFAULT_SPEED } from '@/lib/constants'
import type { Preset } from '@/types'

interface Props { channelId?: number }
const props = withDefaults(defineProps<Props>(), { channelId: 0 })
const emit = defineEmits<{ (e: 'command', command: any): void }>()

const status = ref('')
const statusText = ref('')
const zoomSpeed = ref(PTZ_DEFAULT_SPEED)
const focusSpeed = ref(PTZ_DEFAULT_SPEED)
const showAddPreset = ref(false)
const newPresetNo = ref(1)
const newPresetName = ref('')
let commandTimer: ReturnType<typeof setInterval> | null = null

const presets = ref<Preset[]>([])

onMounted(async () => {
  if (props.channelId) {
    try {
      const data = await getPresets(props.channelId) as any
      presets.value = data?.list || data || []
    } catch {}
  }
})

function startCommand(direction: string) {
  sendCommand({ action: direction, speed: PTZ_DEFAULT_SPEED })
  commandTimer = setInterval(() => sendCommand({ action: direction, speed: PTZ_DEFAULT_SPEED }), 200)
}

function stopCommand() {
  if (commandTimer) { clearInterval(commandTimer); commandTimer = null }
  sendCommand({ action: 'stop' })
}

async function sendCommand(cmd: any) {
  try {
    await sendDirection(props.channelId, cmd)
    status.value = 'ok'
    statusText.value = ''
    setTimeout(() => { status.value = ''; statusText.value = '' }, 1500)
  } catch {
    status.value = 'error'
    statusText.value = '操作失败'
    setTimeout(() => { status.value = ''; statusText.value = '' }, 1500)
  }
  emit('command', cmd)
}

async function callPreset(no: number) {
  try { await callPresetApi(props.channelId, no) } catch {}
  emit('command', { action: 'call_preset', preset_no: no })
}

async function savePreset() {
  if (!newPresetNo.value || !newPresetName.value) return
  try {
    await savePresetApi(props.channelId, { preset_no: newPresetNo.value, name: newPresetName.value })
    presets.value.push({ preset_no: newPresetNo.value, name: newPresetName.value })
  } catch {}
  showAddPreset.value = false
  newPresetNo.value = presets.value.length + 1
  newPresetName.value = ''
}
</script>
