<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">告警规则</h1>
      <button class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark" @click="openAddModal">+ 新建规则</button>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="px-4 py-3">规则名称</th>
            <th class="px-4 py-3">检测类型</th>
            <th class="px-4 py-3">告警级别</th>
            <th class="px-4 py-3">置信度阈值</th>
            <th class="px-4 py-3">状态</th>
            <th class="px-4 py-3">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="rule in ruleList" :key="rule.id" class="hover:bg-slate-50/50">
            <td class="px-4 py-3 text-sm font-medium text-slate-900">{{ rule.rule_name }}</td>
            <td class="px-4 py-3">
              <div class="flex flex-wrap gap-1">
                <span v-for="t in rule.detect_types" :key="t" class="rounded bg-slate-100 px-1.5 py-0.5 text-xs font-medium text-slate-600">
                  {{ DETECT_TYPE_MAP[t]?.label || t }}
                </span>
              </div>
            </td>
            <td class="px-4 py-3">
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', ALERT_LEVEL_MAP[rule.alert_level]?.bgColor, ALERT_LEVEL_MAP[rule.alert_level]?.color]">
                {{ ALERT_LEVEL_MAP[rule.alert_level]?.label }}
              </span>
            </td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ (rule.confidence_min * 100).toFixed(0) }}%</td>
            <td class="px-4 py-3">
              <button
                :class="['rounded-full px-2 py-0.5 text-xs font-medium', rule.status === 1 ? 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100' : 'bg-slate-50 text-slate-500 hover:bg-slate-100']"
                @click="toggleRule(rule)"
              >{{ rule.status === 1 ? '已启用' : '已禁用' }}</button>
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-3">
                <button class="text-xs text-primary hover:text-primary-dark" @click="editRule(rule)">编辑</button>
                <button class="text-xs text-red-600 hover:text-red-700" @click="confirmDelete(rule)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!ruleList.length">
            <td colspan="6" class="px-4 py-10 text-center text-sm text-slate-400">暂无规则数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40" @click.self="showModal = false">
      <div class="w-full max-w-lg rounded-lg border border-slate-200 bg-white p-5 shadow-xl">
        <h3 class="mb-4 text-sm font-semibold text-slate-900">{{ editingRule ? '编辑规则' : '新建规则' }}</h3>
        <form @submit.prevent="saveRule" class="space-y-3">
          <div>
            <label class="mb-1 block text-xs font-medium text-slate-600">规则名称 <span class="text-red-500">*</span></label>
            <input v-model="ruleForm.rule_name" type="text" required class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-slate-600">检测类型 <span class="text-red-500">*</span></label>
            <div class="flex flex-wrap gap-1.5">
              <label v-for="(info, key) in DETECT_TYPE_MAP" :key="key" class="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs cursor-pointer hover:bg-slate-50" :class="ruleForm.detect_types.includes(key) ? 'border-primary bg-primary/5 text-primary' : 'border-slate-200'">
                <input type="checkbox" :value="key" v-model="ruleForm.detect_types" class="rounded" />
                {{ info.label }}
              </label>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">告警级别</label>
              <select v-model="ruleForm.alert_level" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary">
                <option v-for="(info, key) in ALERT_LEVEL_MAP" :key="key" :value="Number(key)">{{ info.label }}</option>
              </select>
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">置信度阈值</label>
              <input v-model.number="ruleForm.confidence_min" type="number" step="0.05" min="0" max="1" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
          <div class="flex items-center gap-4">
            <label class="flex items-center gap-1.5 text-xs text-slate-600">
              <input type="checkbox" v-model="ruleForm.suppress_enabled" :true-value="1" :false-value="0" class="rounded" /> 告警抑制
            </label>
            <label class="flex items-center gap-1.5 text-xs text-slate-600">
              <input type="checkbox" v-model="ruleForm.notify_websocket" :true-value="1" :false-value="0" class="rounded" /> WebSocket推送
            </label>
          </div>
          <div class="flex justify-end gap-2 pt-1">
            <button type="button" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="showModal = false">取消</button>
            <button type="submit" class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark">保存</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getAlertRuleList, createAlertRule, updateAlertRule, deleteAlertRule, toggleAlertRule } from '@/api/alert-rule'
import { ALERT_LEVEL_MAP } from '@/lib/constants'
import { useDetectTypes } from '@/composables/useDetectTypes'
import { toast } from 'vue-sonner'
import type { AlertRule, CreateAlertRuleRequest } from '@/types'

const { typeMap: DETECT_TYPE_MAP, fetchDetectTypes } = useDetectTypes()

const ruleList = ref<AlertRule[]>([])
const showModal = ref(false)
const editingRule = ref<AlertRule | null>(null)
const ruleForm = ref<CreateAlertRuleRequest>({
  rule_name: '', detect_types: [], alert_level: 2, confidence_min: 0.5,
  suppress_enabled: 1, notify_websocket: 1, notify_internal: 1, notify_webhook: 0
})

async function loadRules() {
  try {
    const data = await getAlertRuleList() as any
    ruleList.value = data?.list || []
  } catch {}
}

function openAddModal() {
  editingRule.value = null
  ruleForm.value = { rule_name: '', detect_types: [], alert_level: 2, confidence_min: 0.5, suppress_enabled: 1, notify_websocket: 1, notify_internal: 1, notify_webhook: 0 }
  showModal.value = true
}

function editRule(rule: AlertRule) {
  editingRule.value = rule
  ruleForm.value = { rule_name: rule.rule_name, detect_types: rule.detect_types, alert_level: rule.alert_level, confidence_min: rule.confidence_min, suppress_enabled: rule.suppress_enabled, notify_websocket: rule.notify_websocket, notify_internal: rule.notify_internal, notify_webhook: rule.notify_webhook }
  showModal.value = true
}

async function saveRule() {
  try {
    if (editingRule.value) { await updateAlertRule(editingRule.value.id, ruleForm.value) }
    else { await createAlertRule(ruleForm.value) }
    toast.success(editingRule.value ? '规则更新成功' : '规则添加成功')
    showModal.value = false
    loadRules()
  } catch {}
}

async function toggleRule(rule: AlertRule) {
  try { await toggleAlertRule(rule.id, rule.status === 1 ? 0 : 1); loadRules() } catch {}
}

async function confirmDelete(rule: AlertRule) {
  if (!confirm(`确定删除规则「${rule.rule_name}」？`)) return
  try { await deleteAlertRule(rule.id); toast.success('规则删除成功'); loadRules() } catch {}
}

onMounted(() => { fetchDetectTypes(); loadRules() })
</script>
