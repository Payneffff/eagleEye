<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">告警统计</h1>
      <div class="flex items-center gap-2">
        <select v-model="timeRange" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary" @change="loadData">
          <option value="today">今日</option>
          <option value="week">本周</option>
          <option value="month">本月</option>
          <option value="quarter">本季度</option>
        </select>
        <button class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="exportReport">导出报表</button>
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
        <h2 class="mb-3 text-sm font-medium text-slate-900">告警趋势</h2>
        <div ref="trendChartRef" class="h-56"></div>
      </div>

      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">类型分布</h2>
        <div ref="typeChartRef" class="h-56"></div>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-4">
      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">通道告警排行</h2>
        <div class="space-y-2">
          <div v-for="(ch, idx) in topChannels" :key="ch.name" class="flex items-center gap-2.5">
            <span class="w-5 text-center text-xs font-semibold" :class="idx < 3 ? 'text-primary' : 'text-slate-400'">{{ idx + 1 }}</span>
            <div class="flex-1">
              <div class="mb-1 flex items-center justify-between text-xs">
                <span class="text-slate-600">{{ ch.name }}</span>
                <span class="font-medium text-slate-900">{{ ch.count }}</span>
              </div>
              <div class="h-1.5 rounded-full bg-slate-100">
                <div class="h-1.5 rounded-full bg-primary transition-all" :style="{ width: (ch.count / maxChannelCount * 100) + '%' }"></div>
              </div>
            </div>
          </div>
          <div v-if="!topChannels.length" class="py-6 text-center text-xs text-slate-400">暂无数据</div>
        </div>
      </div>

      <div class="rounded-lg border border-slate-200 bg-white p-4">
        <h2 class="mb-3 text-sm font-medium text-slate-900">处理效率</h2>
        <div class="space-y-3">
          <div v-for="item in efficiencyData" :key="item.label">
            <div class="mb-1 flex items-center justify-between text-xs">
              <span class="text-slate-500">{{ item.label }}</span>
              <span class="font-medium" :class="item.color">{{ item.value }}</span>
            </div>
            <div class="h-1.5 rounded-full bg-slate-100">
              <div class="h-1.5 rounded-full transition-all" :class="item.barColor" :style="{ width: item.percent + '%' }"></div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { getAlertStatistics } from '@/api/statistics'

const timeRange = ref('week')
const trendChartRef = ref<HTMLDivElement>()
const typeChartRef = ref<HTMLDivElement>()

const metrics = ref<{ label: string; value: string | number; color: string }[]>([])
const topChannels = ref<{ name: string; count: number }[]>([])
const efficiencyData = ref<{ label: string; value: string; percent: number; color: string; barColor: string }[]>([])

const maxChannelCount = computed(() => Math.max(...topChannels.value.map(c => c.count), 1))

let trendChart: any = null
let typeChart: any = null

async function loadData() {
  try {
    const data = await getAlertStatistics({ start_date: timeRange.value }) as any
    metrics.value = [
      { label: '总告警数', value: data?.total || 0, color: 'text-slate-900' },
      { label: '待处理', value: data?.pending || 0, color: 'text-amber-700' },
      { label: '已处理', value: data?.handled || 0, color: 'text-emerald-700' },
      { label: '处理率', value: data?.handle_rate ? `${data.handle_rate}%` : '0%', color: 'text-primary' },
    ]
    topChannels.value = data?.top_channels || []
    efficiencyData.value = [
      { label: '平均确认时间', value: data?.avg_ack_time || '-', percent: data?.avg_ack_percent || 0, color: 'text-primary', barColor: 'bg-primary' },
      { label: '平均处理时间', value: data?.avg_handle_time || '-', percent: data?.avg_handle_percent || 0, color: 'text-amber-600', barColor: 'bg-amber-500' },
      { label: '处理完成率', value: data?.completion_rate ? `${data.completion_rate}%` : '0%', percent: data?.completion_rate || 0, color: 'text-emerald-600', barColor: 'bg-emerald-500' },
    ]
    initCharts(data)
  } catch {}
}

async function initCharts(data: any) {
  try {
    const echarts = await import('echarts')
    if (trendChartRef.value) {
      if (trendChart) trendChart.dispose()
      trendChart = echarts.init(trendChartRef.value)
      trendChart.setOption({
        tooltip: { trigger: 'axis' },
        grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
        xAxis: { type: 'category', data: data?.dates || [], axisLine: { lineStyle: { color: '#e2e8f0' } }, axisLabel: { color: '#94a3b8', fontSize: 11 } },
        yAxis: { type: 'value', axisLine: { show: false }, splitLine: { lineStyle: { color: '#f1f5f9' } }, axisLabel: { color: '#94a3b8', fontSize: 11 } },
        series: [{ type: 'line', data: data?.counts || [], smooth: true, areaStyle: { opacity: 0.08 }, itemStyle: { color: '#2563eb' }, lineStyle: { width: 2 } }]
      })
    }
    if (typeChartRef.value) {
      if (typeChart) typeChart.dispose()
      typeChart = echarts.init(typeChartRef.value)
      typeChart.setOption({
        tooltip: { trigger: 'item' },
        series: [{ type: 'pie', radius: ['40%', '70%'], data: data?.items || [], itemStyle: { borderColor: '#fff', borderWidth: 2 }, emphasis: { itemStyle: { shadowBlur: 10, shadowOffsetX: 0, shadowColor: 'rgba(0,0,0,0.1)' } } }]
      })
    }
  } catch {}
}

function exportReport() {}

function handleResize() { trendChart?.resize(); typeChart?.resize() }

onMounted(() => { loadData(); window.addEventListener('resize', handleResize) })
onUnmounted(() => { trendChart?.dispose(); typeChart?.dispose(); window.removeEventListener('resize', handleResize) })
</script>
