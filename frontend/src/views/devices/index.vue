<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">设备管理</h1>
      <div class="flex items-center gap-2">
        <input v-model="keyword" type="text" placeholder="搜索设备名称/IP" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary focus:ring-1 focus:ring-primary/20" @keyup.enter="searchDevices" />
        <select v-model="filterProtocol" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary">
          <option value="">全部协议</option>
          <option v-for="(label, key) in DEVICE_PROTOCOL_MAP" :key="key" :value="key">{{ label }}</option>
        </select>
        <select v-model="filterStatus" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary">
          <option :value="-1">全部状态</option>
          <option :value="1">在线</option>
          <option :value="0">离线</option>
        </select>
        <button class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark" @click="showAddModal = true">
          + 添加设备
        </button>
        <button class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="triggerImport">
          批量导入
        </button>
        <input ref="fileInputRef" type="file" accept=".xlsx,.xls" class="hidden" @change="handleImport" />
      </div>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="px-4 py-3">设备名称</th>
            <th class="px-4 py-3">IP地址</th>
            <th class="px-4 py-3">协议</th>
            <th class="px-4 py-3">通道数</th>
            <th class="px-4 py-3">状态</th>
            <th class="px-4 py-3">位置</th>
            <th class="px-4 py-3">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="device in deviceList" :key="device.id" class="hover:bg-slate-50/50">
            <td class="px-4 py-3">
              <div class="text-sm font-medium text-slate-900">{{ device.device_name }}</div>
              <div class="text-xs text-slate-400">{{ device.device_code }}</div>
            </td>
            <td class="px-4 py-3 text-sm text-slate-600">{{ device.ip_address }}:{{ device.port }}</td>
            <td class="px-4 py-3">
              <span class="rounded bg-slate-100 px-1.5 py-0.5 text-xs font-medium text-slate-600">
                {{ DEVICE_PROTOCOL_MAP[device.protocol] || device.protocol }}
              </span>
            </td>
            <td class="px-4 py-3 text-sm text-slate-600">{{ device.channel_count }}</td>
            <td class="px-4 py-3">
              <span :class="['inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium', ONLINE_STATUS_MAP[device.online_status]?.bgColor, ONLINE_STATUS_MAP[device.online_status]?.textColor]">
                <span :class="['h-1.5 w-1.5 rounded-full', ONLINE_STATUS_MAP[device.online_status]?.dotColor]"></span>
                {{ ONLINE_STATUS_MAP[device.online_status]?.label }}
              </span>
            </td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ device.location || '-' }}</td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-3">
                <button class="text-xs text-primary hover:text-primary-dark" @click="editDevice(device)">编辑</button>
                <button class="text-xs text-slate-500 hover:text-slate-700" @click="refreshStatus(device.id)">刷新</button>
                <button class="text-xs text-red-600 hover:text-red-700" @click="confirmDelete(device)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!deviceList.length">
            <td colspan="7" class="px-4 py-10 text-center text-sm text-slate-400">暂无设备数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="total > pageSize" class="flex items-center justify-between">
      <span class="text-xs text-slate-400">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page--">上一页</button>
        <span class="text-xs text-slate-500">{{ page }} / {{ totalPages }}</span>
        <button :disabled="page >= totalPages" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page++">下一页</button>
      </div>
    </div>

    <div v-if="showAddModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40" @click.self="showAddModal = false">
      <div class="w-full max-w-lg rounded-lg border border-slate-200 bg-white p-5 shadow-xl">
        <h3 class="mb-4 text-sm font-semibold text-slate-900">{{ editingDevice ? '编辑设备' : '添加设备' }}</h3>
        <form @submit.prevent="saveDevice" class="space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">设备编码 <span class="text-red-500">*</span></label>
              <input v-model="deviceForm.device_code" type="text" required class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">设备名称 <span class="text-red-500">*</span></label>
              <input v-model="deviceForm.device_name" type="text" required class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">IP地址 <span class="text-red-500">*</span></label>
              <input v-model="deviceForm.ip_address" type="text" required class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">端口 <span class="text-red-500">*</span></label>
              <input v-model.number="deviceForm.port" type="number" required class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">协议</label>
              <select v-model="deviceForm.protocol" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary">
                <option v-for="(label, key) in DEVICE_PROTOCOL_MAP" :key="key" :value="key">{{ label }}</option>
              </select>
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">位置</label>
              <input v-model="deviceForm.location" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">用户名</label>
              <input v-model="deviceForm.username" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">密码</label>
              <input v-model="deviceForm.password" type="password" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
          <div class="flex justify-end gap-2 pt-1">
            <button type="button" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="showAddModal = false">取消</button>
            <button type="submit" class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark">{{ editingDevice ? '保存' : '添加' }}</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { getDeviceList, createDevice, updateDevice, deleteDevice, refreshDeviceStatus, importDevices } from '@/api/device'
import { DEVICE_PROTOCOL_MAP, ONLINE_STATUS_MAP } from '@/lib/constants'
import { toast } from 'vue-sonner'
import type { Device, CreateDeviceRequest } from '@/types'

const deviceList = ref<Device[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const filterProtocol = ref('')
const filterStatus = ref(-1)
const showAddModal = ref(false)
const editingDevice = ref<Device | null>(null)
const fileInputRef = ref<HTMLInputElement>()

const deviceForm = ref<CreateDeviceRequest & { password?: string }>({
  device_code: '', device_name: '', protocol: 'RTSP',
  ip_address: '', port: 554, username: '', password: '', location: ''
})

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

async function loadDevices() {
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (keyword.value) params.keyword = keyword.value
    if (filterProtocol.value) params.protocol = filterProtocol.value
    if (filterStatus.value >= 0) params.online_status = filterStatus.value
    const data = await getDeviceList(params) as any
    deviceList.value = data?.list || []
    total.value = data?.total || 0
  } catch {}
}

function searchDevices() { page.value = 1; loadDevices() }
function editDevice(device: Device) {
  editingDevice.value = device
  deviceForm.value = { ...device } as any
  showAddModal.value = true
}

async function saveDevice() {
  try {
    if (editingDevice.value) {
      await updateDevice(editingDevice.value.id, deviceForm.value)
    } else {
      await createDevice(deviceForm.value)
    }
    toast.success(editingDevice.value ? '设备更新成功' : '设备添加成功')
    showAddModal.value = false
    editingDevice.value = null
    loadDevices()
  } catch {}
}

async function confirmDelete(device: Device) {
  if (!confirm(`确定删除设备「${device.device_name}」？`)) return
  try { await deleteDevice(device.id); toast.success('设备删除成功'); loadDevices() } catch {}
}

async function refreshStatus(id: number) {
  try { await refreshDeviceStatus(id); loadDevices() } catch {}
}

function triggerImport() { fileInputRef.value?.click() }

async function handleImport(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  const formData = new FormData()
  formData.append('file', file)
  try { await importDevices(formData); loadDevices() } catch {}
}

watch([filterProtocol, filterStatus], () => { page.value = 1; loadDevices() })
watch(page, loadDevices)
onMounted(loadDevices)
</script>
