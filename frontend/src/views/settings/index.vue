<template>
  <div class="space-y-4">
    <h1 class="text-lg font-semibold text-slate-900">系统设置</h1>

    <div class="grid grid-cols-3 gap-4">
      <div class="col-span-2 space-y-4">
        <div class="rounded-lg border border-slate-200 bg-white p-4">
          <h2 class="mb-3 text-sm font-medium text-slate-900">基础配置</h2>
          <div class="space-y-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">系统名称</label>
              <input v-model="configForm.system_name" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">AI引擎地址</label>
              <input v-model="configForm.ai_engine_url" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">默认置信度阈值</label>
              <input v-model.number="configForm.default_confidence" type="number" min="0" max="100" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
        </div>

        <div class="rounded-lg border border-slate-200 bg-white p-4">
          <h2 class="mb-3 text-sm font-medium text-slate-900">存储配置</h2>
          <div class="space-y-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">截图存储路径</label>
              <input v-model="configForm.snapshot_path" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">截图保留天数</label>
              <input v-model.number="configForm.snapshot_retention_days" type="number" min="1" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">录像保留天数</label>
              <input v-model.number="configForm.recording_retention_days" type="number" min="1" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
        </div>

        <div class="rounded-lg border border-slate-200 bg-white p-4">
          <h2 class="mb-3 text-sm font-medium text-slate-900">告警配置</h2>
          <div class="space-y-3">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm text-slate-700">告警声音提醒</p>
                <p class="text-xs text-slate-400">收到新告警时播放提示音</p>
              </div>
              <button
                :class="['rounded-full px-3 py-1 text-xs font-medium', configForm.alert_sound_enabled ? 'bg-primary text-white' : 'bg-slate-200 text-slate-500']"
                @click="configForm.alert_sound_enabled = !configForm.alert_sound_enabled"
              >{{ configForm.alert_sound_enabled ? '已开启' : '已关闭' }}</button>
            </div>
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm text-slate-700">告警弹窗通知</p>
                <p class="text-xs text-slate-400">收到新告警时弹出通知</p>
              </div>
              <button
                :class="['rounded-full px-3 py-1 text-xs font-medium', configForm.alert_popup_enabled ? 'bg-primary text-white' : 'bg-slate-200 text-slate-500']"
                @click="configForm.alert_popup_enabled = !configForm.alert_popup_enabled"
              >{{ configForm.alert_popup_enabled ? '已开启' : '已关闭' }}</button>
            </div>
          </div>
        </div>

        <div class="flex justify-end gap-2">
          <button class="rounded-md border border-slate-200 px-4 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="loadConfig">重置</button>
          <button class="rounded-md bg-primary px-4 py-1.5 text-sm font-medium text-white hover:bg-primary-dark" @click="saveConfig">保存配置</button>
        </div>
      </div>

      <div class="space-y-4">
        <div class="rounded-lg border border-slate-200 bg-white p-4">
          <h2 class="mb-3 text-sm font-medium text-slate-900">系统信息</h2>
          <div class="space-y-2 text-xs">
            <div class="flex justify-between"><span class="text-slate-400">系统版本</span><span class="font-medium text-slate-700">{{ systemInfo.version }}</span></div>
            <div class="flex justify-between"><span class="text-slate-400">Go版本</span><span class="font-medium text-slate-700">{{ systemInfo.go_version }}</span></div>
            <div class="flex justify-between"><span class="text-slate-400">Vue版本</span><span class="font-medium text-slate-700">{{ systemInfo.vue_version }}</span></div>
            <div class="flex justify-between"><span class="text-slate-400">运行时间</span><span class="font-medium text-slate-700">{{ systemInfo.uptime }}</span></div>
          </div>
        </div>

        <div class="rounded-lg border border-slate-200 bg-white p-4">
          <h2 class="mb-3 text-sm font-medium text-slate-900">服务状态</h2>
          <div class="space-y-2">
            <div v-for="svc in serviceStatus" :key="svc.name" class="flex items-center justify-between">
              <span class="text-xs text-slate-600">{{ svc.name }}</span>
              <span :class="['rounded-full px-1.5 py-0.5 text-[11px] font-medium', svc.status === 'running' ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700']">
                {{ svc.status === 'running' ? '运行中' : '已停止' }}
              </span>
            </div>
          </div>
        </div>

        <div class="rounded-lg border border-slate-200 bg-white p-4">
          <h2 class="mb-3 text-sm font-medium text-slate-900">资源监控</h2>
          <div class="space-y-3">
            <div v-for="res in resourceUsage" :key="res.label">
              <div class="mb-1 flex items-center justify-between text-xs">
                <span class="text-slate-500">{{ res.label }}</span>
                <span class="font-medium" :class="res.color">{{ res.value }}%</span>
              </div>
              <div class="h-1.5 rounded-full bg-slate-100">
                <div class="h-1.5 rounded-full transition-all" :class="res.barColor" :style="{ width: res.value + '%' }"></div>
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
import { getSystemConfig, updateSystemConfig, getServiceStatus, getServerResources } from '@/api/system'
import { toast } from 'vue-sonner'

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
    const data = await getSystemConfig() as any
    if (data) {
      configForm.value = {
        system_name: data.system_name || '',
        ai_engine_url: data.ai_engine_url || '',
        default_confidence: Number(data.default_confidence) || 70,
        snapshot_path: data.snapshot_path || '',
        snapshot_retention_days: Number(data.snapshot_retention_days) || 90,
        recording_retention_days: Number(data.recording_retention_days) || 30,
        alert_sound_enabled: data.alert_sound_enabled !== 'false',
        alert_popup_enabled: data.alert_popup_enabled !== 'false',
      }
    }
  } catch {}

  try {
    const [svcData, resData] = await Promise.all([
      getServiceStatus(),
      getServerResources(),
    ]) as any[]

    const svcArr = Array.isArray(svcData) ? svcData : []
    serviceStatus.value = svcArr.map((s: any) => ({ name: s.name, status: s.status }))

    const res = resData || {}
    resourceUsage.value = [
      { label: 'CPU', value: res.cpu?.usage || 0, color: 'text-primary', barColor: 'bg-primary' },
      { label: '内存', value: res.memory?.usage_rate || 0, color: 'text-amber-600', barColor: 'bg-amber-500' },
      { label: 'GPU', value: res.gpu?.utilization || 0, color: 'text-emerald-600', barColor: 'bg-emerald-500' },
      { label: '磁盘', value: res.disk?.usage_rate || 0, color: 'text-red-600', barColor: 'bg-red-500' },
    ]
  } catch {}
}

async function saveConfig() {
  try {
    await updateSystemConfig(configForm.value as any)
    toast.success('系统配置保存成功')
  } catch {}
}

onMounted(loadConfig)
</script>
