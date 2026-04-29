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
        <div class="mt-3 flex items-center gap-1 text-xs" :class="stat.trend > 0 ? 'text-green-600' : 'text-red-500'">
          <TrendingUp v-if="stat.trend > 0" class="h-3.5 w-3.5" />
          <TrendingDown v-else class="h-3.5 w-3.5" />
          {{ Math.abs(stat.trend) }}% 较昨日
        </div>
      </div>
    </div>

    <div class="grid grid-cols-3 gap-5">
      <div class="col-span-2 rounded-xl border bg-white p-5 shadow-sm">
        <div class="mb-4 flex items-center justify-between">
          <h2 class="text-base font-semibold text-gray-900">实时监控</h2>
          <span class="flex items-center gap-1.5 text-xs text-green-600">
            <span class="relative flex h-2 w-2">
              <span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-green-400 opacity-75"></span>
              <span class="relative inline-flex h-2 w-2 rounded-full bg-green-500"></span>
            </span>
            在线运行中
          </span>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div
            v-for="ch in liveChannels"
            :key="ch.id"
            class="group relative aspect-video overflow-hidden rounded-lg bg-gray-900 cursor-pointer"
          >
            <div class="absolute inset-0 flex items-center justify-center text-gray-600">
              <Video class="h-10 w-10 opacity-30" />
            </div>
            <div class="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/80 to-transparent p-3">
              <p class="text-sm font-medium text-white">{{ ch.name }}</p>
              <p class="text-xs text-white/60">{{ ch.location }} · {{ ch.status }}</p>
            </div>
            <div class="absolute top-2 right-2 flex items-center gap-1 rounded-full bg-black/50 px-2 py-0.5 text-xs text-white backdrop-blur-sm opacity-0 transition-opacity group-hover:opacity-100">
              <Eye class="h-3 w-3" /> 点击预览
            </div>
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">最新告警</h2>
        <div class="space-y-3">
          <div
            v-for="alert in recentAlerts"
            :key="alert.id"
            class="flex items-start gap-3 rounded-lg p-3 transition-colors hover:bg-gray-50"
          >
            <div
              :class="[
                'mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-lg',
                alert.level === 1 ? 'bg-red-100 text-red-600' :
                alert.level === 2 ? 'bg-orange-100 text-orange-600' :
                'bg-blue-100 text-blue-600'
              ]"
            >
              <AlertTriangle class="h-4 w-4" />
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium text-gray-900">{{ alert.title }}</p>
              <p class="mt-0.5 truncate text-xs text-gray-500">{{ alert.channel }} · {{ alert.time }}</p>
            </div>
          </div>
        </div>
        <button class="mt-4 w-full rounded-lg border py-2 text-sm text-primary hover:bg-primary/5 transition-colors">
          查看全部告警
        </button>
      </div>
    </div>

    <div class="grid grid-cols-3 gap-5">
      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">设备状态分布</h2>
        <div class="space-y-3">
          <div v-for="item in deviceStats" :key="item.label">
            <div class="flex items-center justify-between text-sm">
              <span class="text-gray-600">{{ item.label }}</span>
              <span class="font-medium">{{ item.count }} 台</span>
            </div>
            <div class="mt-1 h-2 rounded-full bg-gray-100">
              <div
                class="h-2 rounded-full transition-all"
                :class="item.barColor"
                :style="{ width: item.percent + '%' }"
              ></div>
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
              <div class="h-2.5 w-2.5 rounded-full" :style="{ backgroundColor: item.color }"></div>
              <span class="text-sm text-gray-700">{{ item.name }}</span>
            </div>
            <span class="text-sm font-semibold text-gray-900">{{ item.count }}</span>
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">系统资源</h2>
        <div class="space-y-4">
          <div v-for="res in resources" :key="res.label">
            <div class="mb-1 flex items-center justify-between text-sm">
              <span class="text-gray-600">{{ res.label }}</span>
              <span class="font-medium" :class="res.valueColor">{{ res.value }}{{ res.unit }}</span>
            </div>
            <div class="h-2 rounded-full bg-gray-100">
              <div
                class="h-2 rounded-full transition-all"
                :class="res.barColor"
                :style="{ width: res.percent + '%' }"
              ></div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import {
  Video, Eye, TrendingUp, TrendingDown,
  AlertTriangle, Monitor, Users, Shield, Activity, Cpu, HardDrive, Wifi
} from 'lucide-vue-next'

const currentTime = ref('')

let timer: ReturnType<typeof setInterval>

function updateTime() {
  const now = new Date()
  currentTime.value = now.toLocaleString('zh-CN', {
    year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit'
  })
}

onMounted(() => {
  updateTime()
  timer = setInterval(updateTime, 1000)
})

onUnmounted(() => clearInterval(timer))

const stats = [
  { label: '设备总数', value: 50, icon: Monitor, color: 'text-primary', bg: 'bg-primary/10', trend: 8 },
  { label: '在线设备', value: 48, color: 'text-success', bg: 'bg-green-50', icon: Wifi, trend: 2 },
  { label: '今日告警', value: 23, color: 'text-danger', bg: 'bg-red-50', icon: AlertTriangle, trend: -12 },
  { label: 'AI识别次数', value: 18420, color: 'text-secondary', bg: 'bg-purple-50', icon: Activity, trend: 15 },
]

const liveChannels = [
  { id: 1, name: '大门入口', location: 'A区大门', status: '在线' },
  { id: 2, name: '仓库A区', location: '仓库区域', status: '在线' },
  { id: 3, name: '生产车间', location: '车间B栋', status: '在线' },
  { id: 4, name: '停车场', location: '北侧停车场', status: '在线' },
]

const recentAlerts = [
  { id: 1, title: '未戴安全帽检测', channel: '生产车间-03', time: '2分钟前', level: 2 },
  { id: 2, title: '人员入侵预警', channel: '仓库A区-01', time: '8分钟前', level: 1 },
  { id: 3, title: '未穿反光衣', channel: '生产车间-02', time: '15分钟前', level: 3 },
  { id: 4, title: '区域占用提醒', channel: '停车场-01', time: '32分钟前', level: 4 },
]

const deviceStats = [
  { label: '海康威视', count: 28, percent: 56, barColor: 'bg-primary' },
  { label: '大华', count: 16, percent: 32, barColor: 'bg-secondary' },
  { label: '宇视', count: 4, percent: 8, barColor: 'bg-blue-500' },
  { label: '其他', count: 2, percent: 4, barColor: 'bg-gray-400' },
]

const aiStats = [
  { type: 'person_intrusion', name: '人员入侵', count: 5203, color: '#667eea' },
  { type: 'helmet_missing', name: '未戴安全帽', count: 3891, color: '#ef4444' },
  { type: 'vest_missing', name: '未穿反光衣', count: 2156, color: '#f59e0b' },
  { type: 'vehicle_detection', name: '车辆检测', count: 4521, color: '#22c55e' },
  { type: 'smoke_fire', name: '烟火检测', count: 128, color: '#f97316' },
  { type: 'area_occupancy', name: '区域占用', count: 892, color: '#06b6d4' },
]

const resources = [
  { label: 'CPU 使用率', value: 42, unit: '%', percent: 42, barColor: 'bg-primary', valueColor: 'text-primary' },
  { label: '内存使用率', value: 68, unit: '%', percent: 68, barColor: 'bg-warning', valueColor: 'text-warning' },
  { label: 'GPU 使用率', value: 35, unit: '%', percent: 35, barColor: 'bg-success', valueColor: 'text-success' },
  { label: '磁盘使用率', value: 75, unit: '%', percent: 75, barColor: 'bg-danger', valueColor: 'text-danger' },
]
</script>
