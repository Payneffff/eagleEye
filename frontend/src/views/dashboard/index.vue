<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">工作台</h1>
      <span class="text-sm text-gray-500">{{ currentTime }}</span>
    </div>

    <div class="grid grid-cols-4 gap-5">
      <div
        v-for="(stat, idx) in stats"
        :key="idx"
        class="rounded-xl border bg-white p-5 shadow-sm transition-shadow hover:shadow-md"
      >
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-gray-500">{{ stat.label }}</p>
            <p class="mt-1 text-3xl font-bold" :class="stat.color">{{ stat.value }}</p>
          </div>
          <div :class="['flex h-12 w-12 items-center justify-center rounded-xl', stat.bg]">
            <component :is="stat.icon" class="h-6 w-6 text-white" />
          </div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-3 gap-5">
      <div class="col-span-2 rounded-xl border bg-white p-5 shadow-sm">
        <div class="mb-4 flex items-center justify-between">
          <h2 class="text-base font-semibold text-gray-900">实时监控</h2>
          <router-link to="/monitor" class="text-sm text-primary hover:text-primary-dark transition-colors">查看全部</router-link>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div
            v-for="ch in liveChannels"
            :key="ch.id"
            class="group relative aspect-video overflow-hidden rounded-lg bg-gray-900 cursor-pointer"
            @click="$router.push('/monitor')"
          >
            <div class="absolute inset-0 flex items-center justify-center text-gray-600">
              <Video class="h-10 w-10 opacity-30" />
            </div>
            <div class="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/80 to-transparent p-3">
              <p class="text-sm font-medium text-white">{{ ch.channel_name }}</p>
              <p class="text-xs text-white/60">{{ ch.device_name }}</p>
            </div>
          </div>
          <div v-if="!liveChannels.length" class="col-span-2 flex items-center justify-center py-12 text-gray-400">
            <Video :size="40" class="mr-3 opacity-30" /> 暂无在线通道
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <div class="mb-4 flex items-center justify-between">
          <h2 class="text-base font-semibold text-gray-900">最新告警</h2>
          <router-link to="/alerts" class="text-sm text-primary hover:text-primary-dark transition-colors">查看全部</router-link>
        </div>
        <div class="space-y-3">
          <div
            v-for="alert in recentAlerts"
            :key="alert.id"
            class="flex items-start gap-3 rounded-lg p-3 transition-colors hover:bg-gray-50"
          >
            <div
              :class="[
                'mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-lg',
                ALERT_LEVEL_MAP[alert.alert_level]?.bgColor || 'bg-gray-100',
                ALERT_LEVEL_MAP[alert.alert_level]?.color || 'text-gray-600'
              ]"
            >
              <AlertTriangle class="h-4 w-4" />
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium text-gray-900">{{ alert.alert_title }}</p>
              <p class="mt-0.5 truncate text-xs text-gray-500">{{ alert.channel_name }}</p>
            </div>
          </div>
          <div v-if="!recentAlerts.length" class="py-8 text-center text-gray-400 text-sm">暂无告警</div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-3 gap-5">
      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">系统资源</h2>
        <div class="space-y-4">
          <div v-for="res in resources" :key="res.label">
            <div class="mb-1 flex items-center justify-between text-sm">
              <span class="text-gray-600">{{ res.label }}</span>
              <span class="font-medium" :class="res.valueColor">{{ res.value }}{{ res.unit }}</span>
            </div>
            <div class="h-2 rounded-full bg-gray-100">
              <div class="h-2 rounded-full transition-all" :class="res.barColor" :style="{ width: res.percent + '%' }"></div>
            </div>
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">AI识别统计</h2>
        <div class="space-y-3">
          <div
            v-for="item in aiStats"
            :key="item.type"
            class="flex items-center justify-between rounded-lg px-3 py-2"
          >
            <div class="flex items-center gap-2">
              <span class="text-sm text-gray-700">{{ item.name }}</span>
            </div>
            <span class="text-sm font-semibold text-gray-900">{{ item.count }}</span>
          </div>
          <div v-if="!aiStats.length" class="py-4 text-center text-gray-400 text-sm">暂无数据</div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">设备状态</h2>
        <div class="flex items-center justify-center py-4">
          <div class="relative h-32 w-32">
            <svg viewBox="0 0 100 100" class="-rotate-90">
              <circle cx="50" cy="50" r="40" fill="none" stroke="#f3f4f6" stroke-width="10" />
              <circle cx="50" cy="50" r="40" fill="none" stroke="#22c55e" stroke-width="10"
                :stroke-dasharray="`${deviceOnlineRate * 2.51} ${251 - deviceOnlineRate * 2.51}`" stroke-linecap="round" />
            </svg>
            <div class="absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-2xl font-bold text-gray-900">{{ deviceOnlineRate }}%</span>
              <span class="text-xs text-gray-500">在线率</span>
            </div>
          </div>
        </div>
        <div class="mt-2 space-y-2 text-sm">
          <div class="flex justify-between"><span class="text-gray-500">在线设备</span><span class="font-medium text-green-600">{{ overviewStats?.online_devices || 0 }} 台</span></div>
          <div class="flex justify-between"><span class="text-gray-500">离线设备</span><span class="font-medium text-red-500">{{ overviewStats?.offline_devices || 0 }} 台</span></div>
          <div class="flex justify-between"><span class="text-gray-500">总设备数</span><span class="font-medium text-gray-900">{{ overviewStats?.total_devices || 0 }} 台</span></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Video, AlertTriangle, Monitor, Activity, Wifi
} from 'lucide-vue-next'
import { getOverview } from '@/api/statistics'
import { getAlerts } from '@/api/alert'
import { getChannelList } from '@/api/channel'
import { ALERT_LEVEL_MAP } from '@/lib/constants'
import type { DashboardStats } from '@/types'

const currentTime = ref('')
const overviewStats = ref<DashboardStats | null>(null)
const liveChannels = ref<any[]>([])
const recentAlerts = ref<any[]>([])
const aiStats = ref<{ type: string; name: string; count: number }[]>([])

let timer: ReturnType<typeof setInterval>

function updateTime() {
  const now = new Date()
  currentTime.value = now.toLocaleString('zh-CN', {
    year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit'
  })
}

const stats = computed(() => {
  const s = overviewStats.value
  return [
    { label: '设备总数', value: s?.total_devices || 0, icon: Monitor, color: 'text-primary', bg: 'bg-primary/10' },
    { label: '在线设备', value: s?.online_devices || 0, color: 'text-success', bg: 'bg-green-50', icon: Wifi },
    { label: '今日告警', value: s?.today_alerts || 0, color: 'text-danger', bg: 'bg-red-50', icon: AlertTriangle },
    { label: 'AI识别次数', value: s?.today_detections || 0, color: 'text-secondary', bg: 'bg-purple-50', icon: Activity },
  ]
})

const deviceOnlineRate = computed(() => {
  const s = overviewStats.value
  if (!s || !s.total_devices) return 0
  return Math.round(s.online_devices / s.total_devices * 100)
})

const resources = computed(() => {
  const s = overviewStats.value
  return [
    { label: 'CPU 使用率', value: s?.cpu_usage || 0, unit: '%', percent: s?.cpu_usage || 0, barColor: 'bg-primary', valueColor: 'text-primary' },
    { label: '内存使用率', value: s?.memory_usage || 0, unit: '%', percent: s?.memory_usage || 0, barColor: 'bg-warning', valueColor: 'text-warning' },
    { label: 'GPU 使用率', value: s?.gpu_usage || 0, unit: '%', percent: s?.gpu_usage || 0, barColor: 'bg-success', valueColor: 'text-success' },
    { label: '磁盘使用率', value: s?.disk_usage || 0, unit: '%', percent: s?.disk_usage || 0, barColor: 'bg-danger', valueColor: 'text-danger' },
  ]
})

async function loadData() {
  try {
    const data = await getOverview() as any
    overviewStats.value = data
  } catch {}

  try {
    const data = await getChannelList({ page: 1, page_size: 4, online_status: 1 }) as any
    liveChannels.value = data?.list || []
  } catch {}

  try {
    const data = await getAlerts({ page: 1, page_size: 4 }) as any
    recentAlerts.value = data?.list || []
  } catch {}
}

onMounted(() => {
  updateTime()
  timer = setInterval(updateTime, 1000)
  loadData()
})

onUnmounted(() => clearInterval(timer))
