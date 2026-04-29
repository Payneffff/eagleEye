<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">告警规则</h1>
      <button class="inline-flex items-center gap-2 rounded-lg bg-gradient-to-r from-primary to-secondary px-4 py-2.5 text-sm font-medium text-white shadow-sm hover:shadow-md transition-all" @click="showAddModal = true">
        <Plus class="h-4 w-4" /> 新建规则
      </button>
    </div>

    <div class="grid grid-cols-3 gap-4">
      <div v-for="(stat, idx) in statsCards" :key="idx" class="rounded-xl bg-white p-5 shadow-sm">
        <div :class="['flex h-10 w-10 items-center justify-center rounded-xl', stat.bg]">
          <component :is="stat.icon" class="h-5 w-5 text-white" />
        </div>
        <p class="mt-3 text-2xl font-bold text-gray-900">{{ stat.value }}</p>
        <p class="text-xs text-gray-500">{{ stat.label }}</p>
      </div>
    </div>

    <div class="space-y-3">
      <div v-for="rule in ruleList" :key="rule.id" class="rounded-xl border bg-white p-5 shadow-sm transition-shadow hover:shadow-md">
        <div class="flex items-start justify-between">
          <div>
            <h3 class="font-semibold text-gray-900">{{ rule.rule_name }}</h3>
            <div class="mt-2 flex flex-wrap gap-1.5">
              <span v-for="type in rule.detect_types" :key="type" class="rounded-full bg-purple-50 px-2 py-0.5 text-xs font-medium text-purple-700">{{ typeNames[type] || type }}</span>
            </div>
          </div>
          <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', rule.status === 1 ? 'bg-green-50 text-green-700' : 'bg-gray-100 text-gray-500']">
            {{ rule.status === 1 ? '启用' : '禁用' }}
          </span>
        </div>

        <div class="mt-4 grid grid-cols-4 gap-4 border-t pt-4 text-xs text-gray-500">
          <div><span class="block text-gray-400">置信度阈值</span><span class="font-semibold text-gray-700">{{ (rule.confidence_min * 100).toFixed(0) }}%</span></div>
          <div><span class="block text-gray-400">告警级别</span><span :class="['font-semibold', levelColors[rule.alert_level]]">{{ levelNames[rule.alert_level] }}</span></div>
          <div><span class="block text-gray-400">生效时段</span><span class="font-semibold text-gray-700">{{ rule.time_start || '00:00' }} - {{ rule.time_end || '23:59' }}</span></div>
          <div><span class="block text-gray-400">抑制时长</span><span class="font-semibold text-gray-700">{{ rule.suppress_duration }}s</span></div>
        </div>

        <div class="mt-3 flex gap-2">
          <button class="rounded-lg px-3 py-1.5 text-xs font-medium text-primary hover:bg-primary/10 transition-colors">编辑</button>
          <button class="rounded-lg px-3 py-1.5 text-xs font-medium text-danger hover:bg-red-50 transition-colors">删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Plus, Settings, CheckCircle, AlertTriangle } from 'lucide-vue-next'

const showAddModal = ref(false)
const levelNames: Record<number, string> = { 1: '紧急', 2: '重要', 3: '一般', 4: '提示' }
const levelColors: Record<number, string> = { 1: 'text-red-600', 2: 'text-orange-600', 3: 'text-blue-600', 4: 'text-gray-500' }
const typeNames: Record<string, string> = {
  person_intrusion: '人员入侵', helmet_missing: '未戴安全帽', vest_missing: '未穿反光衣',
  vehicle_detection: '车辆检测', smoke_fire: '烟火检测', area_occupancy: '区域占用',
}

const statsCards = [
  { label: '总规则数', value: 3, icon: Settings, bg: 'bg-gradient-to-br from-primary to-secondary' },
  { label: '已启用', value: 3, icon: CheckCircle, bg: 'bg-green-500' },
  { label: '识别类型覆盖', value: 6, icon: AlertTriangle, bg: 'bg-orange-500' },
]

const ruleList = ref([
  { id: 1, rule_name: '车间区域入侵检测', detect_types: ['person_intrusion'], confidence_min: 0.75, time_start: '08:00', time_end: '20:00', alert_level: 2, suppress_duration: 30, status: 1 },
  { id: 2, rule_name: '安全规范检查', detect_types: ['helmet_missing', 'vest_missing'], confidence_min: 0.70, time_start: '07:00', time_end: '22:00', alert_level: 3, suppress_duration: 60, status: 1 },
  { id: 3, rule_name: '烟火预警', detect_types: ['smoke_fire'], confidence_min: 0.65, time_start: '', time_end: '', alert_level: 1, suppress_duration: 10, status: 1 },
])
</script>
