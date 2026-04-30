<template>
  <div class="space-y-5">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">工作台</h1>
      <span class="text-sm text-slate-400">{{ currentTime }}</span>
    </div>

    <div class="grid grid-cols-4 gap-4">
      <div
        v-for="(stat, idx) in stats"
        :key="idx"
        class="rounded-lg border border-slate-200 bg-white p-4"
      >
        <div class="flex items-center justify-between">
          <div>
            <p class="text-xs text-slate-500">{{ stat.label }}</p>
            <p class="mt-1 text-2xl font-semibold" :class="stat.color">{{ stat.value }}</p>
          </div>
          <div :class="['flex h-9 w-9 items-center justify-center rounded-md', stat.iconBg]">
            <component :is="stat.icon" class="h-4 w-4" :class="stat.iconColor" />
          </div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-3 gap-4">
      <div class="col-span-2 rounded-lg border border-slate-200 bg-white p-4">
        <div class="mb-3 flex items-center justify-between">
          <h2 class="text-sm font-medium text-slate-900">实时监控</h2>
          <router-link to="/monitor" class="text-xs text-primary hover:text-primary-dark">查看全部</router-link>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div
            v-for="ch in liveChannels"
            :key="ch.id"
            class="group relative aspect-video overflow-hidden rounded-md bg-slate-900 cursor-pointer"
            @click="$router.push('/monitor')"
          >
            <div class="absolute inset-0 flex items-center justify-center text-slate-600">
              <Video class="h-8 w-8 opacity-30" />
            </div>
            <div class="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/70 to-transparent px-2.5 py-2">
              <p class="text-xs font-medium text-white">{{ ch.channel_name }}</p>
              <p class="text-[11px] text-white/50">{{ ch.device_name }}</p>
            </div>
          </div>
          <div v-if="!liveChannels.length" class="col-span-2 flex items-center justify-center py-10 text-sm text-slate-400">
            <Video :size="32" class="mr-2 opacity-30" /> 暂无在线通道
          </div>
        </div>
      </div>

      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <div class="mb-3 flex items-center justify-between">
          <h2 class="text-sm font-medium text-slate-900">最新告警</h2>
          <router-link to="/alerts" class="text-xs text-primary hover:text-primary-dark">查看全部</router-link>
        </div>
        <div class="space-y-2">
          <div
            v-for="alert in recentAlerts"
            :key="alert.id"
            class="flex items-start gap-2.5 rounded-md px-2.5 py-2 transition-colors hover:bg-slate-50"
          >
            <div
              :class="[
                'mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-md',
                ALERT_LEVEL_MAP[alert.alert_level]?.bgColor || 'bg-slate-50',
                ALERT_LEVEL_MAP[alert.alert_level]?.color || 'text-slate-500'
              ]"
            >
              <AlertTriangle class="h-3 w-3" />
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-xs font-medium text-slate-800">{{ alert.alert_title }}</p>
              <p class="truncate text-[11px] text-slate-400">{{ alert.channel_name }}</p>
            </div>
          </div>
          <div v-if="!recentAlerts.length" class="py-6 text-center text-xs text-slate-400">暂无告警</div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-3 gap-4">
      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">系统资源</h2>
        <div class="space-y-3">
          <div v-for="res in resources" :key="res.label">
            <div class="mb-1 flex items-center justify-between text-xs">
              <span class="text-slate-500">{{ res.label }}</span>
              <span class="font-medium" :class="res.valueColor">{{ res.value }}{{ res.unit }}</span>
            </div>
            <div class="h-1.5 rounded-full bg-slate-100">
              <div class="h-1.5 rounded-full transition-all" :class="res.barColor" :style="{ width: res.percent + '%' }"></div>
            </div>
          </div>
        </div>
      </div>

      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">AI识别统计</h2>
        <div class="space-y-2">
          <div
            v-for="item in aiStats"
            :key="item.type"
            class="flex items-center justify-between rounded-md px-2.5 py-1.5"
          >
            <span class="text-xs text-slate-600">{{ item.name }}</span>
            <span class="text-xs font-semibold text-slate-900">{{ item.count }}</span>
          </div>
          <div v-if="!aiStats.length" class="py-4 text-center text-xs text-slate-400">暂无数据</div>
        </div>
      </div>

      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">设备状态</h2>
        <div class="flex items-center justify-center py-3">
          <div class="relative h-28 w-28">
            <svg viewBox="0 0 100 100" class="-rotate-90">
              <circle cx="50" cy="50" r="40" fill="none" stroke="#f1f5f9" stroke-width="8" />
              <circle cx="50" cy="50" r="40" fill="none" stroke="#2563eb" stroke-width="8"
                :stroke-dasharray="`${deviceOnlineRate * 2.51} ${251 - deviceOnlineRate * 2.51}`" stroke-linecap="round" />
            </svg>
            <div class="absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-xl font-semibold text-slate-900">{{ deviceOnlineRate }}%</span>
              <span class="text-[11px] text-slate-400">在线率</span>
            </div>
          </div>
        </div>
        <div class="mt-1 space-y-1.5 text-xs">
          <div class="flex justify-between"><span class="text-slate-400">在线设备</span><span class="font-medium text-emerald-600">{{ overviewStats?.online_devices || 0 }} 台</span></div>
          <div class="flex justify-between"><span class="text-slate-400">离线设备</span><span class="font-medium text-slate-500">{{ overviewStats?.offline_devices || 0 }} 台</span></div>
          <div class="flex justify-between"><span class="text-slate-400">总设备数</span><span class="font-medium text-slate-700">{{ overviewStats?.total_devices || 0 }} 台</span></div>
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
    { label: '设备总数', value: s?.total_devices || 0, icon: Monitor, color: 'text-slate-900', iconBg: 'bg-slate-50', iconColor: 'text-slate-600' },
    { label: '在线设备', value: s?.online_devices || 0, color: 'text-emerald-700', icon: Wifi, iconBg: 'bg-emerald-50', iconColor: 'text-emerald-600' },
    { label: '今日告警', value: s?.today_alerts || 0, color: 'text-red-700', icon: AlertTriangle, iconBg: 'bg-red-50', iconColor: 'text-red-600' },
    { label: 'AI识别次数', value: s?.today_detections || 0, color: 'text-blue-700', icon: Activity, iconBg: 'bg-blue-50', iconColor: 'text-blue-600' },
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
    { label: '内存使用率', value: s?.memory_usage || 0, unit: '%', percent: s?.memory_usage || 0, barColor: 'bg-amber-500', valueColor: 'text-amber-600' },
    { label: 'GPU 使用率', value: s?.gpu_usage || 0, unit: '%', percent: s?.gpu_usage || 0, barColor: 'bg-emerald-500', valueColor: 'text-emerald-600' },
    { label: '磁盘使用率', value: s?.disk_usage || 0, unit: '%', percent: s?.disk_usage || 0, barColor: 'bg-red-500', valueColor: 'text-red-600' },
  ]
})

async function loadData() {
  try {
    const data = await getOverview() as any
    overviewStats.value = data

    if (data?.detect_types) {
      aiStats.value = data.detect_types.map((t: any) => ({
        type: t.code || t.type,
        name: t.name || t.label,
        count: t.count || t.today_count || 0,
      }))
    }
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
</script>
