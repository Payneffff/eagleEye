<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">告警统计</h1>
      <div class="flex items-center gap-3">
        <select v-model="timeRange" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" @change="loadData">
          <option value="today">今日</option>
          <option value="week">本周</option>
          <option value="month">本月</option>
          <option value="quarter">本季度</option>
        </select>
        <button class="rounded-lg border border-gray-200 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors" @click="exportReport">导出报表</button>
      </div>
    </div>

    <div class="grid grid-cols-4 gap-4">
      <div v-for="metric in metrics" :key="metric.label" class="rounded-xl border bg-white p-5 shadow-sm">
        <p class="text-sm text-gray-500">{{ metric.label }}</p>
        <p class="mt-1 text-2xl font-bold" :class="metric.color">{{ metric.value }}</p>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-6">
      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">告警趋势</h2>
        <div ref="trendChartRef" class="h-64"></div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">类型分布</h2>
        <div ref="typeChartRef" class="h-64"></div>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-6">
      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">通道告警排行</h2>
        <div class="space-y-2">
          <div v-for="(ch, idx) in topChannels" :key="ch.name" class="flex items-center gap-3">
            <span class="w-6 text-center text-sm font-bold" :class="idx < 3 ? 'text-primary' : 'text-gray-400'">{{ idx + 1 }}</span>
            <div class="flex-1">
              <div class="mb-1 flex items-center justify-between text-sm">
                <span class="text-gray-700">{{ ch.name }}</span>
                <span class="font-medium text-gray-900">{{ ch.count }}</span>
              </div>
              <div class="h-2 rounded-full bg-gray-100">
                <div class="h-2 rounded-full bg-primary transition-all" :style="{ width: (ch.count / maxChannelCount * 100) + '%' }"></div>
              </div>
            </div>
          </div>
          <div v-if="!topChannels.length" class="py-6 text-center text-sm text-gray-400">暂无数据</div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">处理效率</h2>
        <div class="space-y-4">
          <div v-for="item in efficiencyData" :key="item.label">
            <div class="mb-1 flex items-center justify-between text-sm">
              <span class="text-gray-600">{{ item.label }}</span>
              <span class="font-medium" :class="item.color">{{ item.value }}</span>
            </div>
            <div class="h-2 rounded-full bg-gray-100">
              <div class="h-2 rounded-full transition-all" :class="item.barColor" :style="{ width: item.percent + '%' }"></div>
            </div>
          </div>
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

const metrics = ref<{ label: string; value: string | number; color: string }[]>([])
const topChannels = ref<{ name: string; count: number }[]>([])
const efficiencyData = ref<{ label: string; value: string; percent: number; color: string; barColor: string }[]>([])

const maxChannelCount = computed(() => Math.max(...topChannels.value.map(c => c.count), 1))

let trendChart: any = null
let typeChart: any = null

async function loadData() {
  try {
    const data = await request.get('/statistics/alert', { params: { time_range: timeRange.value } }) as any
    metrics.value = [
      { label: '总告警数', value: data?.total || 0, color: 'text-gray-900' },
      { label: '待处理', value: data?.pending || 0, color: 'text-yellow-600' },
      { label: '已处理', value: data?.handled || 0, color: 'text-green-600' },
      { label: '处理率', value: data?.handle_rate ? `${data.handle_rate}%` : '0%', color: 'text-primary' },
    ]
    topChannels.value = data?.top_channels || []
    efficiencyData.value = [
      { label: '平均确认时间', value: data?.avg_ack_time || '-', percent: data?.avg_ack_percent || 0, color: 'text-primary', barColor: 'bg-primary' },
      { label: '平均处理时间', value: data?.avg_handle_time || '-', percent: data?.avg_handle_percent || 0, color: 'text-warning', barColor: 'bg-warning' },
      { label: '处理完成率', value: data?.completion_rate ? `${data.completion_rate}%` : '0%', percent: data?.completion_rate || 0, color: 'text-success', barColor: 'bg-success' },
    ]
  } catch {}
}

async function initCharts() {
  try {
    const echarts = await import('echarts')
    if (trendChartRef.value) {
      trendChart = echarts.init(trendChartRef.value)
      const trendData = await request.get('/statistics/alert/trend', { params: { time_range: timeRange.value } }) as any
      trendChart.setOption({
        tooltip: { trigger: 'axis' },
        grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
        xAxis: { type: 'category', data: trendData?.dates || [] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', data: trendData?.counts || [], smooth: true, areaStyle: { opacity: 0.1 }, itemStyle: { color: '#667eea' } }]
      })
    }
    if (typeChartRef.value) {
      typeChart = echarts.init(typeChartRef.value)
      const typeData = await request.get('/statistics/alert/type-distribution', { params: { time_range: timeRange.value } }) as any
      typeChart.setOption({
        tooltip: { trigger: 'item' },
        series: [{ type: 'pie', radius: ['40%', '70%'], data: typeData?.items || [], emphasis: { itemStyle: { shadowBlur: 10, shadowOffsetX: 0, shadowColor: 'rgba(0,0,0,0.5)' } } }]
      })
    }
  } catch {}
}

function exportReport() {}

function handleResize() { trendChart?.resize(); typeChart?.resize() }

onMounted(() => { loadData(); initCharts(); window.addEventListener('resize', handleResize) })
onUnmounted(() => { trendChart?.dispose(); typeChart?.dispose(); window.removeEventListener('resize', handleResize) })
