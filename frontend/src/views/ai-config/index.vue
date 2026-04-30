<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">AI检测配置</h1>
      <button class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark" @click="openBatchModal">批量配置</button>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="px-4 py-3">通道名称</th>
            <th class="px-4 py-3">AI开关</th>
            <th class="px-4 py-3">检测类型</th>
            <th class="px-4 py-3">置信度</th>
            <th class="px-4 py-3">检测间隔</th>
            <th class="px-4 py-3">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="config in channelConfigs" :key="config.channel_id" class="hover:bg-slate-50/50">
            <td class="px-4 py-3 text-sm font-medium text-slate-900">{{ config.channel_name || `通道 ${config.channel_id}` }}</td>
            <td class="px-4 py-3">
              <button
                :class="['rounded-full px-2 py-0.5 text-xs font-medium', config.ai_enabled ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-50 text-slate-500']"
                @click="toggleAI(config)"
              >{{ config.ai_enabled ? '已启用' : '已禁用' }}</button>
            </td>
            <td class="px-4 py-3">
              <div class="flex flex-wrap gap-1">
                <span v-for="key in enabledDetectTypes(config)" :key="key" class="rounded bg-slate-100 px-1.5 py-0.5 text-xs font-medium text-slate-600">
                  {{ DETECT_TYPE_MAP[key]?.label || key }}
                </span>
              </div>
            </td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ (config.confidence_min * 100).toFixed(0) }}%</td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ config.detect_interval }}s</td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-3">
                <button class="text-xs text-primary hover:text-primary-dark" @click="editConfig(config)">配置</button>
                <button class="text-xs text-slate-500 hover:text-slate-700" @click="editROI(config)">ROI</button>
              </div>
            </td>
          </tr>
          <tr v-if="!channelConfigs.length">
            <td colspan="6" class="px-4 py-10 text-center text-sm text-slate-400">暂无配置数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showEditModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40" @click.self="showEditModal = false">
      <div class="w-full max-w-lg rounded-lg border border-slate-200 bg-white p-5 shadow-xl">
        <h3 class="mb-4 text-sm font-semibold text-slate-900">AI配置 - {{ editForm.channel_name || `通道 ${editForm.channel_id}` }}</h3>
        <form @submit.prevent="saveConfig" class="space-y-3">
          <div>
            <label class="mb-1.5 block text-xs font-medium text-slate-600">检测类型</label>
            <div class="flex flex-wrap gap-1.5">
              <label v-for="(info, key) in DETECT_TYPE_MAP" :key="key" class="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs cursor-pointer hover:bg-slate-50" :class="editForm[key] ? 'border-primary bg-primary/5 text-primary' : 'border-slate-200'">
                <input type="checkbox" v-model="editForm[key]" class="rounded" />
                {{ info.label }}
              </label>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">置信度阈值</label>
              <input v-model.number="editForm.confidence_min" type="number" step="0.05" min="0.1" max="1" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">检测间隔(秒)</label>
              <input v-model.number="editForm.detect_interval" type="number" min="1" max="60" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-slate-600">告警抑制时长(秒)</label>
            <input v-model.number="editForm.alert_suppress_duration" type="number" min="0" max="3600" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
          </div>
          <div class="flex justify-end gap-2 pt-1">
            <button type="button" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="showEditModal = false">取消</button>
            <button type="submit" class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark">保存</button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="showBatchModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40" @click.self="showBatchModal = false">
      <div class="w-full max-w-lg rounded-lg border border-slate-200 bg-white p-5 shadow-xl">
        <h3 class="mb-4 text-sm font-semibold text-slate-900">批量配置</h3>
        <form @submit.prevent="applyBatchConfig" class="space-y-3">
          <div>
            <label class="mb-1 block text-xs font-medium text-slate-600">选择通道</label>
            <div class="flex flex-wrap gap-1.5">
              <label v-for="config in channelConfigs" :key="config.channel_id" class="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs cursor-pointer" :class="batchChannelIds.includes(config.channel_id) ? 'border-primary bg-primary/5 text-primary' : 'border-slate-200'">
                <input type="checkbox" :value="config.channel_id" v-model="batchChannelIds" class="rounded" />
                {{ config.channel_name || `通道 ${config.channel_id}` }}
              </label>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">置信度阈值</label>
              <input v-model.number="batchForm.confidence_min" type="number" step="0.05" min="0.1" max="1" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">检测间隔(秒)</label>
              <input v-model.number="batchForm.detect_interval" type="number" min="1" max="60" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
          <div class="flex justify-end gap-2 pt-1">
            <button type="button" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="showBatchModal = false">取消</button>
            <button type="submit" class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark">应用</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getChannelAIConfig, saveChannelAIConfig, batchSaveAIConfig } from '@/api/channel'
import { useDetectTypes } from '@/composables/useDetectTypes'
import { toast } from 'vue-sonner'
import type { AIConfig } from '@/types'

const { typeMap: DETECT_TYPE_MAP, fetchDetectTypes } = useDetectTypes()

const channelConfigs = ref<(AIConfig & { channel_name?: string })[]>([])
const showEditModal = ref(false)
const showBatchModal = ref(false)
const editForm = ref<any>({})
const batchChannelIds = ref<number[]>([])
const batchForm = ref({ confidence_min: 0.5, detect_interval: 3 })

const DETECT_FIELDS = ['detect_person', 'detect_vehicle', 'detect_helmet', 'detect_vest', 'detect_intrusion', 'detect_smoke_fire', 'detect_area_occupancy', 'detect_loitering', 'detect_fall']

function enabledDetectTypes(config: AIConfig): string[] {
  return DETECT_FIELDS.filter(f => (config as any)[f]).map(f => f.replace('detect_', ''))
}

async function loadConfigs() {
  try {
    const data = await getChannelAIConfig(0) as any
    channelConfigs.value = Array.isArray(data) ? data : (data?.list || [])
  } catch {}
}

function editConfig(config: AIConfig) {
  editForm.value = { ...config }
  showEditModal.value = true
}

function editROI(_config: AIConfig) {}

async function saveConfig() {
  try {
    await saveChannelAIConfig(editForm.value.channel_id, editForm.value)
    toast.success('配置保存成功')
    showEditModal.value = false
    loadConfigs()
  } catch {}
}

async function toggleAI(config: AIConfig) {
  try {
    await saveChannelAIConfig(config.channel_id, { ...config, ai_enabled: !config.ai_enabled })
    loadConfigs()
  } catch {}
}

function openBatchModal() {
  batchChannelIds.value = []
  showBatchModal.value = true
}

async function applyBatchConfig() {
  if (!batchChannelIds.value.length) return
  try {
    await batchSaveAIConfig({ channel_ids: batchChannelIds.value, config: batchForm.value as any })
    toast.success('批量配置成功')
    showBatchModal.value = false
    loadConfigs()
  } catch {}
}

onMounted(() => { fetchDetectTypes(); loadConfigs() })
</script>
