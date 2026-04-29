<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">告警中心</h1>
      <div class="flex items-center gap-3">
        <div class="flex items-center rounded-lg border bg-white p-1">
          <button
            v-for="tab in tabs"
            :key="tab.value"
            :class="[
              'rounded-md px-3 py-1.5 text-sm font-medium transition-all',
              activeTab === tab.value ? 'bg-primary text-white shadow-sm' : 'text-gray-500 hover:text-gray-700'
            ]"
            @click="activeTab = tab.value"
          >
            {{ tab.label }}
            <span v-if="tab.count" class="ml-1 rounded-full bg-red-500 px-1.5 py-0.5 text-[10px] text-white">{{ tab.count }}</span>
          </button>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-4 gap-4">
      <div v-for="(stat, idx) in statsCards" :key="idx" class="rounded-xl bg-white p-4 shadow-sm">
        <p class="text-xs text-gray-500">{{ stat.label }}</p>
        <p class="mt-1 text-2xl font-bold" :class="stat.color">{{ stat.value }}</p>
      </div>
    </div>

    <div class="space-y-3">
      <div
        v-for="alert in alertList"
        :key="alert.id"
        class="group rounded-xl border bg-white p-4 shadow-sm transition-all hover:shadow-md"
      >
        <div class="flex items-start gap-4">
          <div
            :class="[
              'mt-0.5 flex h-10 w-10 shrink-0 items-center justify-center rounded-xl',
              alert.level === 1 ? 'bg-red-100 text-red-600' :
              alert.level === 2 ? 'bg-orange-100 text-orange-600' :
              alert.level === 3 ? 'bg-blue-100 text-blue-600' :
              'bg-gray-100 text-gray-500'
            ]"
          >
            <AlertTriangle class="h-5 w-5" />
          </div>

          <div class="min-w-0 flex-1">
            <div class="flex items-center justify-between">
              <h3 class="font-medium text-gray-900">{{ alert.title }}</h3>
              <span
                :class="[
                  'rounded-full px-2 py-0.5 text-xs font-medium',
                  alert.status === 0 ? 'bg-yellow-50 text-yellow-700' :
                  alert.status === 1 ? 'bg-blue-50 text-blue-700' :
                  'bg-green-50 text-green-700'
                ]"
              >
                {{ statusMap[alert.status] }}
              </span>
            </div>
            <p class="mt-1 text-sm text-gray-500">{{ alert.content }}</p>
            <div class="mt-2 flex items-center gap-4 text-xs text-gray-400">
              <span>{{ alert.channel }}</span>
              <span>置信度: {{ (alert.confidence * 100).toFixed(0) }}%</span>
              <span>{{ alert.time }}</span>
            </div>
          </div>

          <div class="flex shrink-0 gap-2 opacity-0 transition-opacity group-hover:opacity-100">
            <button class="rounded-lg px-3 py-1.5 text-xs font-medium text-primary hover:bg-primary/10 transition-colors">确认</button>
            <button class="rounded-lg px-3 py-1.5 text-xs font-medium text-gray-600 hover:bg-gray-100 transition-colors">处理</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { AlertTriangle } from 'lucide-vue-next'

const activeTab = ref('all')
const statusMap: Record<number, string> = { 0: '待处理', 1: '已确认', 2: '已处理' }

const tabs = [
  { label: '全部', value: 'all', count: 23 },
  { label: '待处理', value: 'pending', count: 8 },
  { label: '紧急', value: 'urgent', count: 2 },
]

const statsCards = [
  { label: '今日告警总数', value: 23, color: 'text-gray-900' },
  { label: '待处理', value: 8, color: 'text-warning' },
  { label: '已确认', value: 12, color: 'text-blue-600' },
  { label: '已处理', value: 3, color: 'text-green-600' },
]

const alertList = ref([
  { id: 1, title: '未戴安全帽检测', content: '生产车间-03 检测到人员未佩戴安全帽，AI置信度 92%', channel: '生产车间-03', confidence: 0.92, level: 2, status: 0, time: '2分钟前' },
  { id: 2, title: '人员入侵预警', content: '仓库A区-01 检测到非授权人员进入限制区域', channel: '仓库A区-01', confidence: 0.87, level: 1, status: 0, time: '8分钟前' },
  { id: 3, title: '未穿反光衣', content: '生产车间-02 检测到作业人员未穿反光背心', channel: '生产车间-02', confidence: 0.85, level: 3, status: 1, time: '15分钟前' },
  { id: 4, title: '区域占用提醒', content: '停车场-01 消防通道被车辆占用超过30分钟', channel: '停车场-01', confidence: 0.95, level: 4, status: 2, time: '32分钟前' },
  { id: 5, title: '烟火预警', content: '仓库B区检测到疑似烟雾信号，建议立即核查', channel: '仓库B区-02', confidence: 0.78, level: 1, status: 0, time: '45分钟前' },
])
</script>
