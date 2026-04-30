<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">数据统计</h1>
      <div class="flex items-center gap-2">
        <select v-model="timeRange" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary" @change="loadData">
          <option value="today">今日</option>
          <option value="week">本周</option>
          <option value="month">本月</option>
          <option value="quarter">本季度</option>
        </select>
      </div>
    </div>

    <div class="grid grid-cols-4 gap-3">
      <div v-for="metric in metrics" :key="metric.label" class="rounded-lg border border-slate-200 bg-white p-3">
        <p class="text-xs text-slate-500">{{ metric.label }}</p>
        <p class="mt-0.5 text-xl font-semibold" :class="metric.color">{{ metric.value }}</p>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-4">
      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">设备在线趋势</h2>
        <div ref="deviceTrendRef" class="h-56"></div>
      </div>
      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">告警级别分布</h2>
        <div ref="alertLevelRef" class="h-56"></div>
      </div>
    </div>

    <div class="rounded-lg border border-slate-200 bg-white p-4">
      <h2 class="mb-3 text-sm font-medium text-slate-900">检测类型统计</h2>
      <div ref="detectTypeRef" class="h-56"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { getOverview, getAlertStatistics } from '@/api/statistics'

const timeRange = ref('week')
const deviceTrendRef = ref<HTMLDivElement>()
const alertLevelRef = ref<HTMLDivElement>()
const detectTypeRef = ref<HTMLDivElement>()

const metrics = ref<{ label: string; value: string | number; color: string }[]>([])

let deviceChart: any = null
let alertChart: any = null
let detectChart: any = null

async function loadData() {
  try {
    const [overview, alertStats] = await Promise.all([
      getOverview(),
      getAlertStatistics({ start_date: timeRange.value }),
    ]) as any[]

    metrics.value = [
      { label: '设备总数', value: overview?.total_devices || 0, color: 'text-slate-900' },
      { label: '在线设备', value: overview?.online_devices || 0, color: 'text-emerald-700' },
      { label: '今日告警', value: overview?.today_alerts || 0, color: 'text-amber-700' },
      { label: '今日识别', value: overview?.today_detections || 0, color: 'text-primary' },
    ]

    initCharts(overview, alertStats)
  } catch {}
}

async function initCharts(overview: any, alertStats: any) {
  try {
    const echarts = await import('echarts')
    if (deviceTrendRef.value) {
      if (deviceChart) deviceChart.dispose()
      deviceChart = echarts.init(deviceTrendRef.value)
      deviceChart.setOption({
        tooltip: { trigger: 'axis' },
        grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
        xAxis: { type: 'category', data: overview?.dates || [], axisLine: { lineStyle: { color: '#e2e8f0' } }, axisLabel: { color: '#94a3b8', fontSize: 11 } },
        yAxis: { type: 'value', axisLine: { show: false }, splitLine: { lineStyle: { color: '#f1f5f9' } }, axisLabel: { color: '#94a3b8', fontSize: 11 } },
        series: [{ type: 'line', data: overview?.online_trend || [], smooth: true, areaStyle: { opacity: 0.08 }, itemStyle: { color: '#2563eb' }, lineStyle: { width: 2 } }]
      })
    }
    if (alertLevelRef.value) {
      if (alertChart) alertChart.dispose()
      alertChart = echarts.init(alertLevelRef.value)
      alertChart.setOption({
        tooltip: { trigger: 'item' },
        series: [{ type: 'pie', radius: ['40%', '70%'], data: alertStats?.level_items || [], itemStyle: { borderColor: '#fff', borderWidth: 2 } }]
      })
    }
    if (detectTypeRef.value) {
      if (detectChart) detectChart.dispose()
      detectChart = echarts.init(detectTypeRef.value)
      detectChart.setOption({
        tooltip: { trigger: 'axis' },
        grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
        xAxis: { type: 'category', data: (overview?.detect_types || []).map((t: any) => t.name || t.label), axisLine: { lineStyle: { color: '#e2e8f0' } }, axisLabel: { color: '#94a3b8', fontSize: 11 } },
        yAxis: { type: 'value', axisLine: { show: false }, splitLine: { lineStyle: { color: '#f1f5f9' } }, axisLabel: { color: '#94a3b8', fontSize: 11 } },
        series: [{ type: 'bar', data: (overview?.detect_types || []).map((t: any) => t.count || t.today_count || 0), itemStyle: { color: '#2563eb', borderRadius: [3, 3, 0, 0] }, barWidth: '40%' }]
      })
    }
  } catch {}
}

function handleResize() { deviceChart?.resize(); alertChart?.resize(); detectChart?.resize() }

onMounted(() => { loadData(); window.addEventListener('resize', handleResize) })
onUnmounted(() => { deviceChart?.dispose(); alertChart?.dispose(); detectChart?.dispose(); window.removeEventListener('resize', handleResize) })
</script>
