<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">操作日志</h1>
      <div class="flex items-center gap-2">
        <select v-model="filterModule" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary">
          <option value="">全部模块</option>
          <option v-for="(info, key) in LOG_MODULE_MAP" :key="key" :value="key">{{ info.label }}</option>
        </select>
        <input v-model="keyword" type="text" placeholder="搜索操作人" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary focus:ring-1 focus:ring-primary/20" @keyup.enter="searchLogs" />
        <button class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="exportLogs">导出日志</button>
      </div>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="px-4 py-3">操作人</th>
            <th class="px-4 py-3">模块</th>
            <th class="px-4 py-3">操作</th>
            <th class="px-4 py-3">内容</th>
            <th class="px-4 py-3">IP地址</th>
            <th class="px-4 py-3">时间</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="log in logList" :key="log.id" class="hover:bg-slate-50/50">
            <td class="px-4 py-3 text-sm font-medium text-slate-900">{{ log.operator_name }}</td>
            <td class="px-4 py-3">
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', LOG_MODULE_MAP[log.module]?.bgColor || 'bg-slate-50', LOG_MODULE_MAP[log.module]?.textColor || 'text-slate-500']">
                {{ LOG_MODULE_MAP[log.module]?.label || log.module }}
              </span>
            </td>
            <td class="px-4 py-3">
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', LOG_ACTION_MAP[log.action]?.bgColor || 'bg-slate-50', LOG_ACTION_MAP[log.action]?.textColor || 'text-slate-500']">
                {{ LOG_ACTION_MAP[log.action]?.label || log.action }}
              </span>
            </td>
            <td class="max-w-xs truncate px-4 py-3 text-sm text-slate-500">{{ log.content }}</td>
            <td class="px-4 py-3 text-sm text-slate-400">{{ log.ip_address }}</td>
            <td class="px-4 py-3 text-xs text-slate-400">{{ log.created_at }}</td>
          </tr>
          <tr v-if="!logList.length">
            <td colspan="6" class="px-4 py-10 text-center text-sm text-slate-400">暂无日志数据</td>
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
import { getOperationLogs, exportOperationLogs } from '@/api/operation-log'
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
    if (keyword.value) params.username = keyword.value
    if (filterModule.value) params.module = filterModule.value
    const data = await getOperationLogs(params) as any
    logList.value = data?.list || []
    total.value = data?.total || 0
  } catch {}
}

function searchLogs() { page.value = 1; loadLogs() }

async function exportLogs() {
  try {
    const res = await exportOperationLogs({ module: filterModule.value }) as any
    const url = URL.createObjectURL(res)
    const a = document.createElement('a')
    a.href = url; a.download = `operation_logs_${Date.now()}.json`; a.click()
    URL.revokeObjectURL(url)
  } catch {}
}

watch([filterModule], () => { page.value = 1; loadLogs() })
watch(page, loadLogs)
onMounted(loadLogs)
</script>
