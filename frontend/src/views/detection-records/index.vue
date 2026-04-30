<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">识别记录</h1>
      <div class="flex items-center gap-2">
        <select v-model="filterType" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary">
          <option value="">全部类型</option>
          <option v-for="(info, key) in DETECT_TYPE_MAP" :key="key" :value="key">{{ info.label }}</option>
        </select>
        <input v-model="keyword" type="text" placeholder="搜索通道名称" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary focus:ring-1 focus:ring-primary/20" @keyup.enter="searchRecords" />
        <button class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="exportRecords">导出</button>
      </div>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="px-4 py-3">通道</th>
            <th class="px-4 py-3">检测类型</th>
            <th class="px-4 py-3">目标</th>
            <th class="px-4 py-3">置信度</th>
            <th class="px-4 py-3">延迟</th>
            <th class="px-4 py-3">截图</th>
            <th class="px-4 py-3">时间</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="rec in recordList" :key="rec.id" class="hover:bg-slate-50/50">
            <td class="px-4 py-3 text-sm text-slate-900">{{ rec.channel_name }}</td>
            <td class="px-4 py-3">
              <span :class="['rounded bg-slate-100 px-1.5 py-0.5 text-xs font-medium text-slate-600', DETECT_TYPE_MAP[rec.detect_type]?.bgColor, DETECT_TYPE_MAP[rec.detect_type]?.color]">
                {{ DETECT_TYPE_MAP[rec.detect_type]?.label || rec.detect_type }}
              </span>
            </td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ rec.class_name }}</td>
            <td class="px-4 py-3 text-sm font-medium text-slate-900">{{ (rec.confidence * 100).toFixed(1) }}%</td>
            <td class="px-4 py-3 text-sm text-slate-400">{{ rec.latency_ms }}ms</td>
            <td class="px-4 py-3">
              <img v-if="rec.snapshot_url" :src="rec.snapshot_url" class="h-9 w-13 rounded object-cover" />
              <span v-else class="text-xs text-slate-400">无截图</span>
            </td>
            <td class="px-4 py-3 text-xs text-slate-400">{{ rec.created_at }}</td>
          </tr>
          <tr v-if="!recordList.length">
            <td colspan="7" class="px-4 py-10 text-center text-sm text-slate-400">暂无识别记录</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="total > pageSize" class="flex items-center justify-between">
      <span class="text-xs text-slate-400">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page--">上一页</button>
        <span class="text-xs text-slate-500">{{ page }} / {{ totalPages }}</span>
        <button :disabled="page >= totalPages" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page++">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { getDetectionRecords, exportDetectionRecords } from '@/api/detection'
import { useDetectTypes } from '@/composables/useDetectTypes'
import type { DetectionRecord } from '@/types'

const { typeMap: DETECT_TYPE_MAP, fetchDetectTypes } = useDetectTypes()

const recordList = ref<DetectionRecord[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const filterType = ref('')

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

async function loadRecords() {
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (keyword.value) params.keyword = keyword.value
    if (filterType.value) params.detect_type = filterType.value
    const data = await getDetectionRecords(params) as any
    recordList.value = data?.list || []
    total.value = data?.total || 0
  } catch {}
}

function searchRecords() { page.value = 1; loadRecords() }

async function exportRecords() {
  try {
    const res = await exportDetectionRecords({ detect_type: filterType.value }) as any
    const url = URL.createObjectURL(res)
    const a = document.createElement('a')
    a.href = url; a.download = `detection_records_${Date.now()}.json`; a.click()
    URL.revokeObjectURL(url)
  } catch {}
}

watch([filterType], () => { page.value = 1; loadRecords() })
watch(page, loadRecords)
onMounted(() => { fetchDetectTypes(); loadRecords() })
</script>
