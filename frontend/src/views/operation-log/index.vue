<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">操作日志</h1>
      <div class="flex items-center gap-3">
        <select v-model="filterModule" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
          <option value="">全部模块</option>
          <option v-for="(info, key) in LOG_MODULE_MAP" :key="key" :value="key">{{ info.label }}</option>
        </select>
        <input v-model="keyword" type="text" placeholder="搜索操作人" class="rounded-lg border border-gray-200 px-4 py-2 text-sm outline-none focus:border-primary" @keyup.enter="searchLogs" />
        <button class="rounded-lg border border-gray-200 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors" @click="exportLogs">导出日志</button>
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="px-6 py-4">操作人</th>
            <th class="px-6 py-4">模块</th>
            <th class="px-6 py-4">操作</th>
            <th class="px-6 py-4">内容</th>
            <th class="px-6 py-4">IP地址</th>
            <th class="px-6 py-4">时间</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="log in logList" :key="log.id" class="hover:bg-gray-50 transition-colors">
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ log.operator_name }}</td>
            <td class="px-6 py-4">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', LOG_MODULE_MAP[log.module]?.bgColor || 'bg-gray-100', LOG_MODULE_MAP[log.module]?.textColor || 'text-gray-600']">
                {{ LOG_MODULE_MAP[log.module]?.label || log.module }}
              </span>
            </td>
            <td class="px-6 py-4">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', LOG_ACTION_MAP[log.action]?.bgColor || 'bg-gray-100', LOG_ACTION_MAP[log.action]?.textColor || 'text-gray-600']">
                {{ LOG_ACTION_MAP[log.action]?.label || log.action }}
              </span>
            </td>
            <td class="max-w-xs truncate px-6 py-4 text-sm text-gray-600">{{ log.content }}</td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ log.ip_address }}</td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ log.created_at }}</td>
          </tr>
          <tr v-if="!logList.length">
            <td colspan="6" class="px-6 py-12 text-center text-gray-400">暂无日志数据</td>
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
import request from '@/api/request'
import { LOG_MODULE_MAP, LOG_ACTION_MAP } from '@/lib/constants'
import type { OperationLog } from '@/types'

const logList = ref<OperationLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const filterModule = ref('')

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

async function loadLogs() {
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (keyword.value) params.keyword = keyword.value
    if (filterModule.value) params.module = filterModule.value
    const data = await request.get('/system/logs', { params }) as any
    logList.value = data?.list || []
    total.value = data?.total || 0
  } catch {}
}

function searchLogs() { page.value = 1; loadLogs() }

async function exportLogs() {
  try {
    const res = await request.get('/system/logs/export', { params: { module: filterModule.value }, responseType: 'blob' }) as any
    const url = URL.createObjectURL(res)
    const a = document.createElement('a')
    a.href = url; a.download = `operation_logs_${Date.now()}.xlsx`; a.click()
    URL.revokeObjectURL(url)
  } catch {}
}

watch([filterModule], () => { page.value = 1; loadLogs() })
watch(page, loadLogs)
onMounted(loadLogs)
