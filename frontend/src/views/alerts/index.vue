<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">告警中心</h1>
      <div class="flex items-center gap-2">
        <select v-model="filterLevel" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary">
          <option :value="0">全部级别</option>
          <option :value="1">紧急</option>
          <option :value="2">重要</option>
          <option :value="3">一般</option>
          <option :value="4">提示</option>
        </select>
        <select v-model="filterStatus" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary">
          <option :value="-1">全部状态</option>
          <option :value="0">待处理</option>
          <option :value="1">已确认</option>
          <option :value="2">已处理</option>
        </select>
        <button class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark disabled:opacity-50" @click="batchHandle" :disabled="!selectedIds.length">批量处理 ({{ selectedIds.length }})</button>
      </div>
    </div>

    <div class="grid grid-cols-4 gap-3">
      <div v-for="card in statsCards" :key="card.label" class="rounded-lg border border-slate-200 bg-white p-3">
        <p class="text-xs text-slate-500">{{ card.label }}</p>
        <p class="mt-0.5 text-xl font-semibold" :class="card.color">{{ card.value }}</p>
      </div>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="w-10 px-3 py-3"><input type="checkbox" v-model="selectAll" @change="toggleSelectAll" class="rounded" /></th>
            <th class="px-3 py-3">告警信息</th>
            <th class="px-3 py-3">通道</th>
            <th class="px-3 py-3">级别</th>
            <th class="px-3 py-3">状态</th>
            <th class="px-3 py-3">时间</th>
            <th class="px-3 py-3">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="alert in alertList" :key="alert.id" class="hover:bg-slate-50/50">
            <td class="px-3 py-2.5"><input type="checkbox" :value="alert.id" v-model="selectedIds" class="rounded" /></td>
            <td class="px-3 py-2.5">
              <div class="text-sm font-medium text-slate-900">{{ alert.alert_title }}</div>
              <div class="text-xs text-slate-400">{{ alert.alert_type }}</div>
            </td>
            <td class="px-3 py-2.5 text-sm text-slate-500">{{ alert.channel_name }}</td>
            <td class="px-3 py-2.5">
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', ALERT_LEVEL_MAP[alert.alert_level]?.bgColor, ALERT_LEVEL_MAP[alert.alert_level]?.color]">
                {{ ALERT_LEVEL_MAP[alert.alert_level]?.label }}
              </span>
            </td>
            <td class="px-3 py-2.5">
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', ALERT_STATUS_MAP[alert.status]?.bgColor, ALERT_STATUS_MAP[alert.status]?.color]">
                {{ ALERT_STATUS_MAP[alert.status]?.label }}
              </span>
            </td>
            <td class="px-3 py-2.5 text-xs text-slate-400">{{ alert.created_at }}</td>
            <td class="px-3 py-2.5">
              <div class="flex items-center gap-3">
                <button v-if="alert.status === 0" class="text-xs text-primary hover:text-primary-dark" @click="ackAlert(alert.id)">确认</button>
                <button v-if="alert.status <= 1" class="text-xs text-emerald-600 hover:text-emerald-700" @click="handleAlert(alert.id)">处理</button>
                <button class="text-xs text-slate-500 hover:text-slate-700" @click="viewDetail(alert)">详情</button>
              </div>
            </td>
          </tr>
          <tr v-if="!alertList.length">
            <td colspan="7" class="px-4 py-10 text-center text-sm text-slate-400">暂无告警数据</td>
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

    <div v-if="detailAlert" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40" @click.self="detailAlert = null">
      <div class="w-full max-w-lg rounded-lg border border-slate-200 bg-white p-5 shadow-xl">
        <h3 class="mb-4 text-sm font-semibold text-slate-900">告警详情</h3>
        <div class="space-y-2.5 text-sm">
          <div class="flex justify-between"><span class="text-slate-400">告警标题</span><span class="font-medium text-slate-900">{{ detailAlert.alert_title }}</span></div>
          <div class="flex justify-between"><span class="text-slate-400">告警类型</span><span class="text-slate-700">{{ detailAlert.alert_type }}</span></div>
          <div class="flex justify-between"><span class="text-slate-400">通道</span><span class="text-slate-700">{{ detailAlert.channel_name }}</span></div>
          <div class="flex justify-between"><span class="text-slate-400">级别</span><span :class="ALERT_LEVEL_MAP[detailAlert.alert_level]?.color">{{ ALERT_LEVEL_MAP[detailAlert.alert_level]?.label }}</span></div>
          <div class="flex justify-between"><span class="text-slate-400">置信度</span><span class="text-slate-700">{{ (detailAlert.confidence * 100).toFixed(1) }}%</span></div>
          <div class="flex justify-between"><span class="text-slate-400">时间</span><span class="text-slate-700">{{ detailAlert.created_at }}</span></div>
          <div v-if="detailAlert.snapshot_url" class="mt-2">
            <p class="mb-1.5 text-xs text-slate-400">告警截图</p>
            <img :src="detailAlert.snapshot_url" class="w-full rounded-md" />
          </div>
        </div>
        <div class="mt-4 flex justify-end">
          <button class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="detailAlert = null">关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { getAlerts, ackAlert as ackAlertApi, handleAlert as handleAlertApi, batchHandleAlerts } from '@/api/alert'
import { ALERT_LEVEL_MAP, ALERT_STATUS_MAP } from '@/lib/constants'
import { toast } from 'vue-sonner'
import type { Alert } from '@/types'

const alertList = ref<Alert[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filterLevel = ref(0)
const filterStatus = ref(-1)
const selectedIds = ref<number[]>([])
const selectAll = ref(false)
const detailAlert = ref<Alert | null>(null)

const statsCards = computed(() => {
  const pending = alertList.value.filter(a => a.status === 0).length
  const confirmed = alertList.value.filter(a => a.status === 1).length
  const handled = alertList.value.filter(a => a.status === 2).length
  return [
    { label: '总告警', value: total.value, color: 'text-slate-900' },
    { label: '待处理', value: pending, color: 'text-amber-700' },
    { label: '已确认', value: confirmed, color: 'text-blue-700' },
    { label: '已处理', value: handled, color: 'text-emerald-700' },
  ]
})

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

async function loadAlerts() {
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filterLevel.value > 0) params.alert_level = filterLevel.value
    if (filterStatus.value >= 0) params.status = filterStatus.value
    const data = await getAlerts(params) as any
    alertList.value = data?.list || []
    total.value = data?.total || 0
  } catch {}
}

async function ackAlert(id: number) {
  try { await ackAlertApi(id); toast.success('告警已确认'); loadAlerts() } catch {}
}

async function handleAlert(id: number) {
  try { await handleAlertApi(id, { status: 2 }); toast.success('告警已处理'); loadAlerts() } catch {}
}

async function batchHandle() {
  if (!selectedIds.value.length) return
  try {
    await batchHandleAlerts({ ids: selectedIds.value, status: 2 })
    selectedIds.value = []
    selectAll.value = false
    loadAlerts()
  } catch {}
}

function toggleSelectAll() {
  selectedIds.value = selectAll.value ? alertList.value.map(a => a.id) : []
}

function viewDetail(alert: Alert) { detailAlert.value = alert }

watch([filterLevel, filterStatus], () => { page.value = 1; loadAlerts() })
watch(page, loadAlerts)
onMounted(loadAlerts)
</script>
