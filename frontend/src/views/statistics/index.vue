<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">数据统计</h1>
      <div class="flex items-center gap-3">
        <select v-model="timeRange" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" @change="loadData">
          <option value="today">今日</option>
          <option value="week">本周</option>
          <option value="month">本月</option>
        </select>
        <button class="rounded-lg border border-gray-200 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors" @click="exportReport">导出报表</button>
      </div>
    </div>

    <div class="grid grid-cols-5 gap-4">
      <div v-for="card in overviewCards" :key="card.label" class="rounded-xl border bg-white p-4 shadow-sm">
        <p class="text-sm text-gray-500">{{ card.label }}</p>
        <p class="mt-1 text-2xl font-bold" :class="card.color">{{ card.value }}</p>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-6">
      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">识别趋势</h2>
        <div ref="trendChartRef" class="h-64"></div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">识别类型分布</h2>
        <div ref="typeChartRef" class="h-64"></div>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-6">
      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">设备在线率</h2>
        <div class="flex items-center gap-6">
          <div class="relative h-32 w-32">
            <svg viewBox="0 0 100 100" class="-rotate-90">
              <circle cx="50" cy="50" r="40" fill="none" stroke="#f3f4f6" stroke-width="10" />
              <circle cx="50" cy="50" r="40" fill="none" stroke="#22c55e" stroke-width="10"
                :stroke-dasharray="`${onlineRate * 2.51} ${251 - onlineRate * 2.51}`" stroke-linecap="round" />
            </svg>
            <div class="absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-2xl font-bold text-gray-900">{{ onlineRate }}%</span>
              <span class="text-xs text-gray-500">在线率</span>
            </div>
          </div>
          <div class="space-y-3 text-sm">
            <div class="flex items-center gap-2"><span class="h-3 w-3 rounded-full bg-green-500"></span><span class="text-gray-600">在线: {{ onlineDevices }} 台</span></div>
            <div class="flex items-center gap-2"><span class="h-3 w-3 rounded-full bg-red-400"></span><span class="text-gray-600">离线: {{ offlineDevices }} 台</span></div>
            <div class="flex items-center gap-2"><span class="h-3 w-3 rounded-full bg-gray-300"></span><span class="text-gray-600">总计: {{ totalDevices }} 台</span></div>
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">检测类型统计</h2>
        <div class="space-y-3">
          <div v-for="item in detectTypeStats" :key="item.type">
            <div class="mb-1 flex items-center justify-between text-sm">
              <span class="text-gray-700">{{ item.name }}</span>
              <span class="font-medium text-gray-900">{{ item.count }}</span>
            </div>
            <div class="h-2 rounded-full bg-gray-100">
              <div class="h-2 rounded-full bg-primary transition-all" :style="{ width: (item.count / maxDetectCount * 100) + '%' }"></div>
            </div>
          </div>
          <div v-if="!detectTypeStats.length" class="py-4 text-center text-sm text-gray-400">暂无数据</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import request from '@/api/request'

const timeRange = ref('week')
const trendChartRef = ref<HTMLDivElement>()
const typeChartRef = ref<HTMLDivElement>()

const overviewCards = ref<{ label: string; value: number; color: string }[]>([])
const onlineRate = ref(0)
const onlineDevices = ref(0)
const offlineDevices = ref(0)
const totalDevices = ref(0)
const detectTypeStats = ref<{ type: string; name: string; count: number }[]>([])

const maxDetectCount = computed(() => Math.max(...detectTypeStats.value.map(d => d.count), 1))

let trendChart: any = null
let typeChart: any = null

async function loadData() {
  try {
    const data = await request.get('/statistics/overview', { params: { time_range: timeRange.value } }) as any
    overviewCards.value = [
      { label: '总设备数', value: data?.total_devices || 0, color: 'text-gray-900' },
      { label: '在线设备', value: data?.online_devices || 0, color: 'text-green-600' },
      { label: '今日识别', value: data?.today_detections || 0, color: 'text-primary' },
      { label: '今日告警', value: data?.today_alerts || 0, color: 'text-danger' },
      { label: '告警处理率', value: data?.handle_rate || 0, color: 'text-success' },
    ]
    onlineDevices.value = data?.online_devices || 0
    offlineDevices.value = (data?.total_devices || 0) - (data?.online_devices || 0)
    totalDevices.value = data?.total_devices || 0
    onlineRate.value = totalDevices.value ? Math.round(onlineDevices.value / totalDevices.value * 100) : 0
    detectTypeStats.value = data?.detect_types || []
  } catch {}
}

async function initCharts() {
  try {
    const echarts = await import('echarts')
    if (trendChartRef.value) {
      trendChart = echarts.init(trendChartRef.value)
      const trendData = await request.get('/statistics/detection/trend', { params: { time_range: timeRange.value } }) as any
      trendChart.setOption({
        tooltip: { trigger: 'axis' },
        grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
        xAxis: { type: 'category', data: trendData?.dates || [] },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', data: trendData?.counts || [], itemStyle: { color: '#667eea', borderRadius: [4, 4, 0, 0] } }]
      })
    }
    if (typeChartRef.value) {
      typeChart = echarts.init(typeChartRef.value)
      const typeData = await request.get('/statistics/detection/type-distribution', { params: { time_range: timeRange.value } }) as any
      typeChart.setOption({
        tooltip: { trigger: 'item' },
        series: [{ type: 'pie', radius: ['40%', '70%'], data: typeData?.items || [] }]
      })
    }
  } catch {}
}

function exportReport() {}
function handleResize() { trendChart?.resize(); typeChart?.resize() }

onMounted(() => { loadData(); initCharts(); window.addEventListener('resize', handleResize) })
onUnmounted(() => { trendChart?.dispose(); typeChart?.dispose(); window.removeEventListener('resize', handleResize) })
