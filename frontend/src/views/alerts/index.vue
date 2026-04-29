<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">告警中心</h1>
      <div class="flex items-center gap-3">
        <select v-model="filterLevel" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
          <option :value="0">全部级别</option>
          <option :value="1">紧急</option>
          <option :value="2">重要</option>
          <option :value="3">一般</option>
          <option :value="4">提示</option>
        </select>
        <select v-model="filterStatus" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
          <option :value="-1">全部状态</option>
          <option :value="0">待处理</option>
          <option :value="1">已确认</option>
          <option :value="2">已处理</option>
        </select>
        <button class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark transition-colors" @click="batchHandle" :disabled="!selectedIds.length">批量处理 ({{ selectedIds.length }})</button>
      </div>
    </div>

    <div class="grid grid-cols-4 gap-4">
      <div v-for="card in statsCards" :key="card.label" class="rounded-xl border bg-white p-4 shadow-sm">
        <p class="text-sm text-gray-500">{{ card.label }}</p>
        <p class="mt-1 text-2xl font-bold" :class="card.color">{{ card.value }}</p>
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="w-10 px-4 py-3"><input type="checkbox" v-model="selectAll" @change="toggleSelectAll" class="rounded" /></th>
            <th class="px-4 py-3">告警信息</th>
            <th class="px-4 py-3">通道</th>
            <th class="px-4 py-3">级别</th>
            <th class="px-4 py-3">状态</th>
            <th class="px-4 py-3">时间</th>
            <th class="px-4 py-3">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="alert in alertList" :key="alert.id" class="hover:bg-gray-50 transition-colors">
            <td class="px-4 py-3"><input type="checkbox" :value="alert.id" v-model="selectedIds" class="rounded" /></td>
            <td class="px-4 py-3">
              <div class="font-medium text-gray-900">{{ alert.alert_title }}</div>
              <div class="text-xs text-gray-500">{{ alert.alert_type }}</div>
            </td>
            <td class="px-4 py-3 text-sm text-gray-600">{{ alert.channel_name }}</td>
            <td class="px-4 py-3">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', ALERT_LEVEL_MAP[alert.alert_level]?.bgColor, ALERT_LEVEL_MAP[alert.alert_level]?.color]">
                {{ ALERT_LEVEL_MAP[alert.alert_level]?.label }}
              </span>
            </td>
            <td class="px-4 py-3">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', ALERT_STATUS_MAP[alert.status]?.bgColor, ALERT_STATUS_MAP[alert.status]?.color]">
                {{ ALERT_STATUS_MAP[alert.status]?.label }}
              </span>
            </td>
            <td class="px-4 py-3 text-sm text-gray-500">{{ alert.created_at }}</td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-2">
                <button v-if="alert.status === 0" class="text-sm text-primary hover:text-primary-dark" @click="ackAlert(alert.id)">确认</button>
                <button v-if="alert.status <= 1" class="text-sm text-green-600 hover:text-green-700" @click="handleAlert(alert.id)">处理</button>
                <button class="text-sm text-gray-500 hover:text-gray-700" @click="viewDetail(alert)">详情</button>
              </div>
            </td>
          </tr>
          <tr v-if="!alertList.length">
            <td colspan="7" class="px-6 py-12 text-center text-gray-400">暂无告警数据</td>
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

    <div v-if="detailAlert" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="detailAlert = null">
      <div class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl">
        <h3 class="mb-4 text-lg font-semibold text-gray-900">告警详情</h3>
        <div class="space-y-3 text-sm">
          <div class="flex justify-between"><span class="text-gray-500">告警标题</span><span class="font-medium">{{ detailAlert.alert_title }}</span></div>
          <div class="flex justify-between"><span class="text-gray-500">告警类型</span><span>{{ detailAlert.alert_type }}</span></div>
          <div class="flex justify-between"><span class="text-gray-500">通道</span><span>{{ detailAlert.channel_name }}</span></div>
          <div class="flex justify-between"><span class="text-gray-500">级别</span><span :class="ALERT_LEVEL_MAP[detailAlert.alert_level]?.color">{{ ALERT_LEVEL_MAP[detailAlert.alert_level]?.label }}</span></div>
          <div class="flex justify-between"><span class="text-gray-500">置信度</span><span>{{ (detailAlert.confidence * 100).toFixed(1) }}%</span></div>
          <div class="flex justify-between"><span class="text-gray-500">时间</span><span>{{ detailAlert.created_at }}</span></div>
          <div v-if="detailAlert.snapshot_url" class="mt-3">
            <p class="mb-2 text-gray-500">告警截图</p>
            <img :src="detailAlert.snapshot_url" class="w-full rounded-lg" />
          </div>
        </div>
        <div class="mt-4 flex justify-end gap-3">
          <button class="rounded-lg border px-4 py-2 text-sm text-gray-700 hover:bg-gray-50" @click="detailAlert = null">关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { getAlerts, ackAlert as ackAlertApi, handleAlert as handleAlertApi } from '@/api/alert'
import { ALERT_LEVEL_MAP, ALERT_STATUS_MAP } from '@/lib/constants'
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
    { label: '总告警', value: total.value, color: 'text-gray-900' },
    { label: '待处理', value: pending, color: 'text-yellow-600' },
    { label: '已确认', value: confirmed, color: 'text-blue-600' },
    { label: '已处理', value: handled, color: 'text-green-600' },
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
  try { await ackAlertApi(id); loadAlerts() } catch {}
}

async function handleAlert(id: number) {
  try { await handleAlertApi(id, { status: 2 }); loadAlerts() } catch {}
}

async function batchHandle() {
  if (!selectedIds.value.length) return
  try {
    for (const id of selectedIds.value) { await handleAlertApi(id, { status: 2 }) }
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
