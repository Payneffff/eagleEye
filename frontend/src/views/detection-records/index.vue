<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">识别记录</h1>
      <div class="flex items-center gap-3">
        <select v-model="filterType" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
          <option value="">全部类型</option>
          <option v-for="(info, key) in DETECT_TYPE_MAP" :key="key" :value="key">{{ info.label }}</option>
        </select>
        <input v-model="keyword" type="text" placeholder="搜索通道名称" class="rounded-lg border border-gray-200 px-4 py-2 text-sm outline-none focus:border-primary" @keyup.enter="searchRecords" />
        <button class="rounded-lg border border-gray-200 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors" @click="exportRecords">导出</button>
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="px-6 py-4">通道</th>
            <th class="px-6 py-4">检测类型</th>
            <th class="px-6 py-4">目标</th>
            <th class="px-6 py-4">置信度</th>
            <th class="px-6 py-4">延迟</th>
            <th class="px-6 py-4">截图</th>
            <th class="px-6 py-4">时间</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="rec in recordList" :key="rec.id" class="hover:bg-gray-50 transition-colors">
            <td class="px-6 py-4 text-sm text-gray-900">{{ rec.channel_name }}</td>
            <td class="px-6 py-4">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', DETECT_TYPE_MAP[rec.detect_type]?.bgColor || 'bg-gray-100', DETECT_TYPE_MAP[rec.detect_type]?.color || 'text-gray-600']">
                {{ DETECT_TYPE_MAP[rec.detect_type]?.label || rec.detect_type }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm text-gray-600">{{ rec.class_name }}</td>
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ (rec.confidence * 100).toFixed(1) }}%</td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ rec.latency_ms }}ms</td>
            <td class="px-6 py-4">
              <img v-if="rec.snapshot_url" :src="rec.snapshot_url" class="h-10 w-14 rounded object-cover" />
              <span v-else class="text-xs text-gray-400">无截图</span>
            </td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ rec.created_at }}</td>
          </tr>
          <tr v-if="!recordList.length">
            <td colspan="7" class="px-6 py-12 text-center text-gray-400">暂无识别记录</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="total > pageSize" class="flex items-center justify-between">
      <span class="text-sm text-gray-500">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-lg border px-3 py-1.5 text-sm disabled:opacity-50 hover:bg-gray-50" @click="page--">上一页</button>
        <span class="text-sm text-gray-600">第 {{ page }} / {{ totalPages }} 页</span>
        <button :disabled="page >= totalPages" class="rounded-lg border px-3 py-1.5 text-sm disabled:opacity-50 hover:bg-gray-50" @click="page++">下一页</button>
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
