<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-bold text-gray-900">系统设置</h1>

    <div class="grid grid-cols-3 gap-6">
      <div class="col-span-2 space-y-6">
        <div class="rounded-xl border bg-white p-6 shadow-sm">
          <h2 class="mb-4 text-base font-semibold text-gray-900">基础配置</h2>
          <div class="space-y-4">
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">系统名称</label>
              <input v-model="configForm.system_name" type="text" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">AI引擎地址</label>
              <input v-model="configForm.ai_engine_url" type="text" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">默认置信度阈值</label>
              <input v-model.number="configForm.default_confidence" type="number" min="0" max="100" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
        </div>

        <div class="rounded-xl border bg-white p-6 shadow-sm">
          <h2 class="mb-4 text-base font-semibold text-gray-900">存储配置</h2>
          <div class="space-y-4">
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">截图存储路径</label>
              <input v-model="configForm.snapshot_path" type="text" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">截图保留天数</label>
              <input v-model.number="configForm.snapshot_retention_days" type="number" min="1" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">录像保留天数</label>
              <input v-model.number="configForm.recording_retention_days" type="number" min="1" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
        </div>

        <div class="rounded-xl border bg-white p-6 shadow-sm">
          <h2 class="mb-4 text-base font-semibold text-gray-900">告警配置</h2>
          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm font-medium text-gray-700">告警声音提醒</p>
                <p class="text-xs text-gray-500">收到新告警时播放提示音</p>
              </div>
              <button
                :class="['rounded-full px-4 py-1.5 text-sm font-medium transition-colors', configForm.alert_sound_enabled ? 'bg-primary text-white' : 'bg-gray-200 text-gray-600']"
                @click="configForm.alert_sound_enabled = !configForm.alert_sound_enabled"
              >{{ configForm.alert_sound_enabled ? '已开启' : '已关闭' }}</button>
            </div>
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm font-medium text-gray-700">告警弹窗通知</p>
                <p class="text-xs text-gray-500">收到新告警时弹出通知</p>
              </div>
              <button
                :class="['rounded-full px-4 py-1.5 text-sm font-medium transition-colors', configForm.alert_popup_enabled ? 'bg-primary text-white' : 'bg-gray-200 text-gray-600']"
                @click="configForm.alert_popup_enabled = !configForm.alert_popup_enabled"
              >{{ configForm.alert_popup_enabled ? '已开启' : '已关闭' }}</button>
            </div>
          </div>
        </div>

        <div class="flex justify-end gap-3">
          <button class="rounded-lg border px-6 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors" @click="loadConfig">重置</button>
          <button class="rounded-lg bg-primary px-6 py-2 text-sm font-medium text-white hover:bg-primary-dark transition-colors" @click="saveConfig">保存配置</button>
        </div>
      </div>

      <div class="space-y-6">
        <div class="rounded-xl border bg-white p-6 shadow-sm">
          <h2 class="mb-4 text-base font-semibold text-gray-900">系统信息</h2>
          <div class="space-y-3 text-sm">
            <div class="flex justify-between"><span class="text-gray-500">系统版本</span><span class="font-medium">{{ systemInfo.version }}</span></div>
            <div class="flex justify-between"><span class="text-gray-500">Go版本</span><span class="font-medium">{{ systemInfo.go_version }}</span></div>
            <div class="flex justify-between"><span class="text-gray-500">Vue版本</span><span class="font-medium">{{ systemInfo.vue_version }}</span></div>
            <div class="flex justify-between"><span class="text-gray-500">运行时间</span><span class="font-medium">{{ systemInfo.uptime }}</span></div>
          </div>
        </div>

        <div class="rounded-xl border bg-white p-6 shadow-sm">
          <h2 class="mb-4 text-base font-semibold text-gray-900">服务状态</h2>
          <div class="space-y-3">
            <div v-for="svc in serviceStatus" :key="svc.name" class="flex items-center justify-between">
              <span class="text-sm text-gray-700">{{ svc.name }}</span>
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', svc.status === 'running' ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-600']">
                {{ svc.status === 'running' ? '运行中' : '已停止' }}
              </span>
            </div>
          </div>
        </div>

        <div class="rounded-xl border bg-white p-6 shadow-sm">
          <h2 class="mb-4 text-base font-semibold text-gray-900">资源监控</h2>
          <div class="space-y-4">
            <div v-for="res in resourceUsage" :key="res.label">
              <div class="mb-1 flex items-center justify-between text-sm">
                <span class="text-gray-600">{{ res.label }}</span>
                <span class="font-medium" :class="res.color">{{ res.value }}%</span>
              </div>
              <div class="h-2 rounded-full bg-gray-100">
                <div class="h-2 rounded-full transition-all" :class="res.barColor" :style="{ width: res.value + '%' }"></div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import request from '@/api/request'

const configForm = ref({
  system_name: '',
  ai_engine_url: '',
  default_confidence: 70,
  snapshot_path: '',
  snapshot_retention_days: 90,
  recording_retention_days: 30,
  alert_sound_enabled: true,
  alert_popup_enabled: true,
})

const systemInfo = ref({ version: '', go_version: '', vue_version: '', uptime: '' })
const serviceStatus = ref<{ name: string; status: string }[]>([])
const resourceUsage = ref<{ label: string; value: number; color: string; barColor: string }[]>([])

async function loadConfig() {
  try {
    const data = await request.get('/system/config') as any
    if (data) {
      const configs = Array.isArray(data) ? data : (data.list || [])
      const map: Record<string, string> = {}
      configs.forEach((c: any) => { map[c.config_key] = c.config_value })
      configForm.value = {
        system_name: map.system_name || '',
        ai_engine_url: map.ai_engine_url || '',
        default_confidence: Number(map.default_confidence) || 70,
        snapshot_path: map.snapshot_path || '',
        snapshot_retention_days: Number(map.snapshot_retention_days) || 90,
        recording_retention_days: Number(map.recording_retention_days) || 30,
        alert_sound_enabled: map.alert_sound_enabled !== 'false',
        alert_popup_enabled: map.alert_popup_enabled !== 'false',
      }
    }
  } catch {}

  try {
    const data = await request.get('/system/status') as any
    systemInfo.value = { version: data?.version || '', go_version: data?.go_version || '', vue_version: data?.vue_version || '', uptime: data?.uptime || '' }
    serviceStatus.value = data?.services || []
    resourceUsage.value = [
      { label: 'CPU', value: data?.cpu_usage || 0, color: 'text-primary', barColor: 'bg-primary' },
      { label: '内存', value: data?.memory_usage || 0, color: 'text-warning', barColor: 'bg-warning' },
      { label: 'GPU', value: data?.gpu_usage || 0, color: 'text-success', barColor: 'bg-success' },
      { label: '磁盘', value: data?.disk_usage || 0, color: 'text-danger', barColor: 'bg-danger' },
    ]
  } catch {}
}

async function saveConfig() {
  try {
    await request.put('/system/config', configForm.value)
  } catch {}
}

onMounted(loadConfig)
