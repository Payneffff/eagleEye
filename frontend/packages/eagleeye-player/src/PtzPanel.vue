<template>
  <div class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800">
    <div class="mb-3 flex items-center justify-between">
      <h4 class="text-xs font-medium text-gray-900 dark:text-gray-100">云台控制</h4>
      <span
        v-if="statusText"
        :class="[
          'rounded-full px-1.5 py-0.5 text-[11px] font-medium',
          status === 'ok' ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400' : 'bg-red-50 text-red-600 dark:bg-red-900/30 dark:text-red-400'
        ]"
      >{{ statusText }}</span>
    </div>

    <div class="flex flex-col items-center gap-0.5">
      <div class="flex gap-0.5">
        <DirBtn dir="left_up"   @press="startCommand" @release="stopCommand" />
        <DirBtn dir="up"        @press="startCommand" @release="stopCommand" />
        <DirBtn dir="right_up"  @press="startCommand" @release="stopCommand" />
      </div>
      <div class="flex items-center gap-0.5">
        <DirBtn dir="left"      @press="startCommand" @release="stopCommand" />
        <button class="flex h-9 w-9 items-center justify-center rounded-md bg-red-50 text-red-500 hover:bg-red-100 active:scale-95 dark:bg-red-900/20 dark:hover:bg-red-900/40" @click="sendCommand({ action: 'stop' })" title="停止">
          <svg class="h-3 w-3" viewBox="0 0 24 24" fill="currentColor"><rect x="3" y="3" width="18" height="18" rx="2"/></svg>
        </button>
        <DirBtn dir="right"     @press="startCommand" @release="stopCommand" />
      </div>
      <div class="flex gap-0.5">
        <DirBtn dir="left_down"  @press="startCommand" @release="stopCommand" />
        <DirBtn dir="down"       @press="startCommand" @release="stopCommand" />
        <DirBtn dir="right_down" @press="startCommand" @release="stopCommand" />
      </div>
    </div>

    <div class="mt-3 space-y-2">
      <div>
        <p class="mb-1.5 text-[11px] font-medium text-gray-500 dark:text-gray-400">变焦</p>
        <div class="flex items-center gap-2">
          <button class="flex h-7 w-7 items-center justify-center rounded-md bg-gray-50 text-gray-600 hover:bg-[#667eea] hover:text-white dark:bg-gray-700 dark:text-gray-300" @click="sendCommand({ action: 'zoom_in', speed: zoomSpeed })">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="M21 21l-4.3-4.3M11 8v6M8 11h6"/></svg>
          </button>
          <input v-model.number="zoomSpeed" type="range" min="1" max="10" class="h-1 flex-1 cursor-pointer appearance-none rounded-full bg-gray-200 accent-[#667eea] dark:bg-gray-600" />
          <button class="flex h-7 w-7 items-center justify-center rounded-md bg-gray-50 text-gray-600 hover:bg-[#667eea] hover:text-white dark:bg-gray-700 dark:text-gray-300" @click="sendCommand({ action: 'zoom_out', speed: zoomSpeed })">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="M21 21l-4.3-4.3M8 11h6"/></svg>
          </button>
        </div>
      </div>
      <div>
        <p class="mb-1.5 text-[11px] font-medium text-gray-500 dark:text-gray-400">焦距</p>
        <div class="flex items-center gap-2">
          <button class="flex h-7 w-7 items-center justify-center rounded-md bg-gray-50 text-gray-600 hover:bg-[#667eea] hover:text-white dark:bg-gray-700 dark:text-gray-300" @click="sendCommand({ action: 'focus_near', speed: focusSpeed })">
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/><path d="M12 2v4M12 18v4M2 12h4M18 12h4"/></svg>
          </button>
          <input v-model.number="focusSpeed" type="range" min="1" max="10" class="h-1 flex-1 cursor-pointer appearance-none rounded-full bg-gray-200 accent-[#667eea] dark:bg-gray-600" />
          <button class="flex h-7 w-7 items-center justify-center rounded-md bg-gray-50 text-gray-600 hover:bg-[#667eea] hover:text-white dark:bg-gray-700 dark:text-gray-300" @click="sendCommand({ action: 'focus_far', speed: focusSpeed })">
            <svg class="h-3.5 w-3.5 -scale-x-100" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/><path d="M12 2v4M12 18v4M2 12h4M18 12h4"/></svg>
          </button>
        </div>
      </div>
    </div>

    <div class="mt-3 border-t border-gray-100 pt-3 dark:border-gray-700">
      <div class="mb-1.5 flex items-center justify-between">
        <p class="text-[11px] font-medium text-gray-500 dark:text-gray-400">预置位</p>
        <button class="flex h-5 w-5 items-center justify-center rounded text-[#667eea] hover:bg-[#667eea]/10" @click="showAddPreset = !showAddPreset" title="添加预置位">
          <svg class="h-3 w-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14"/></svg>
        </button>
      </div>
      <div class="flex flex-wrap gap-1">
        <button
          v-for="p in presets" :key="p.preset_no"
          class="rounded-md bg-gray-50 px-2 py-1 text-[11px] font-medium text-gray-600 hover:bg-[#667eea]/5 hover:text-[#667eea] dark:bg-gray-700 dark:text-gray-300"
          @click="callPreset(p.preset_no)"
        >{{ p.name }}</button>
        <span v-if="!presets.length" class="text-[11px] text-gray-400 dark:text-gray-500">暂无预置位</span>
      </div>
      <div v-if="showAddPreset" class="mt-2 rounded-md border border-gray-200 bg-gray-50 p-2 dark:border-gray-600 dark:bg-gray-700">
        <div class="flex items-center gap-1.5">
          <input v-model.number="newPresetNo" type="number" min="1" placeholder="编号" class="w-14 rounded border border-gray-200 px-1.5 py-1 text-xs outline-none dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200" />
          <input v-model="newPresetName" type="text" placeholder="名称" class="flex-1 rounded border border-gray-200 px-1.5 py-1 text-xs outline-none dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200" />
          <button class="rounded bg-[#667eea] px-2 py-1 text-xs text-white hover:bg-[#5a6fd6]" @click="savePreset">保存</button>
          <button class="rounded bg-gray-200 px-2 py-1 text-xs text-gray-600 dark:bg-gray-600 dark:text-gray-300" @click="showAddPreset = false">取消</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import DirBtn from './DirBtn.vue'
import type { DataProvider, PTZCommand, PresetInfo } from './types'

interface Props { channelId?: number; dataProvider?: DataProvider }
const props = withDefaults(defineProps<Props>(), { channelId: 0 })
const emit = defineEmits<{ (e: 'command', cmd: PTZCommand): void }>()

const status = ref('')
const statusText = ref('')
const zoomSpeed = ref(5)
const focusSpeed = ref(5)
const showAddPreset = ref(false)
const newPresetNo = ref(1)
const newPresetName = ref('')
const presets = ref<PresetInfo[]>([])

let cmdTimer: ReturnType<typeof setInterval> | null = null

onMounted(async () => {
  if (props.channelId && props.dataProvider?.getPresets) {
    try { const data = await props.dataProvider.getPresets(props.channelId); presets.value = Array.isArray(data) ? data : [] } catch {}
  }
})

function startCommand(dir: string) {
  sendCommand({ action: dir, speed: 5 })
  cmdTimer = setInterval(() => sendCommand({ action: dir, speed: 5 }), 150)
}

function stopCommand() {
  if (cmdTimer) { clearInterval(cmdTimer); cmdTimer = null }
  sendCommand({ action: 'stop' })
}

async function sendCommand(cmd: PTZCommand) {
  emit('command', cmd)
  if (props.dataProvider?.sendPTZCommand) {
    try {
      await props.dataProvider.sendPTZCommand(props.channelId, cmd)
      setStatus('ok', '已执行')
    } catch { setStatus('error', '操作失败') }
  }
}

function setStatus(s: string, t: string) { status.value = s; statusText.value = t; setTimeout(() => { status.value = ''; statusText.value = '' }, 1500) }

async function callPreset(no: number) { sendCommand({ action: 'preset_call', preset_no: no }) }

async function savePreset() {
  if (!newPresetNo.value || !newPresetName.value) return
  if (props.dataProvider?.savePreset) {
    try { await props.dataProvider.savePreset(props.channelId, { preset_no: newPresetNo.value, name: newPresetName.value }) } catch {}
  }
  presets.value.push({ preset_no: newPresetNo.value, name: newPresetName.value })
  showAddPreset.value = false
  newPresetNo.value = presets.value.length + 1
  newPresetName.value = ''
}
</script>
