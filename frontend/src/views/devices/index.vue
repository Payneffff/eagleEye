<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">设备管理</h1>
      <div class="flex items-center gap-3">
        <input v-model="keyword" type="text" placeholder="搜索设备名称/IP" class="rounded-lg border border-gray-200 px-4 py-2 text-sm outline-none focus:border-primary focus:ring-1 focus:ring-primary/30" @keyup.enter="searchDevices" />
        <select v-model="filterProtocol" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
          <option value="">全部协议</option>
          <option v-for="(label, key) in DEVICE_PROTOCOL_MAP" :key="key" :value="key">{{ label }}</option>
        </select>
        <select v-model="filterStatus" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
          <option :value="-1">全部状态</option>
          <option :value="1">在线</option>
          <option :value="0">离线</option>
        </select>
        <button class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark transition-colors" @click="showAddModal = true">
          + 添加设备
        </button>
        <button class="rounded-lg border border-gray-200 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors" @click="triggerImport">
          批量导入
        </button>
        <input ref="fileInputRef" type="file" accept=".xlsx,.xls" class="hidden" @change="handleImport" />
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="px-6 py-4">设备名称</th>
            <th class="px-6 py-4">IP地址</th>
            <th class="px-6 py-4">协议</th>
            <th class="px-6 py-4">通道数</th>
            <th class="px-6 py-4">状态</th>
            <th class="px-6 py-4">位置</th>
            <th class="px-6 py-4">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="device in deviceList" :key="device.id" class="hover:bg-gray-50 transition-colors">
            <td class="px-6 py-4">
              <div class="font-medium text-gray-900">{{ device.device_name }}</div>
              <div class="text-xs text-gray-500">{{ device.device_code }}</div>
            </td>
            <td class="px-6 py-4 text-sm text-gray-600">{{ device.ip_address }}:{{ device.port }}</td>
            <td class="px-6 py-4">
              <span class="rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-medium text-blue-700">
                {{ DEVICE_PROTOCOL_MAP[device.protocol] || device.protocol }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm text-gray-600">{{ device.channel_count }}</td>
            <td class="px-6 py-4">
              <span :class="['inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium', ONLINE_STATUS_MAP[device.online_status]?.bgColor, ONLINE_STATUS_MAP[device.online_status]?.textColor]">
                <span :class="['h-1.5 w-1.5 rounded-full', ONLINE_STATUS_MAP[device.online_status]?.dotColor]"></span>
                {{ ONLINE_STATUS_MAP[device.online_status]?.label }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm text-gray-600">{{ device.location || '-' }}</td>
            <td class="px-6 py-4">
              <div class="flex items-center gap-2">
                <button class="text-sm text-primary hover:text-primary-dark transition-colors" @click="editDevice(device)">编辑</button>
                <button class="text-sm text-gray-500 hover:text-gray-700 transition-colors" @click="refreshStatus(device.id)">刷新</button>
                <button class="text-sm text-red-500 hover:text-red-700 transition-colors" @click="confirmDelete(device)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!deviceList.length">
            <td colspan="7" class="px-6 py-12 text-center text-gray-400">暂无设备数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="total > pageSize" class="flex items-center justify-between">
      <span class="text-sm text-gray-500">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-lg border px-3 py-1.5 text-sm disabled:opacity-50 hover:bg-gray-50" @click="page--">上一页</button>
        <span class="text-sm text-gray-600">第 {{ page }} / {{ totalPages }} 页</span>
        <button :disabled="page >= totalPages" class="rounded-lg border px-3 py-1.5 text-sm disabled:opacity-50 hover:bg-gray-50" @click="page++">下一页</button>
      </div>
    </div>

    <div v-if="showAddModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showAddModal = false">
      <div class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl">
        <h3 class="mb-4 text-lg font-semibold text-gray-900">{{ editingDevice ? '编辑设备' : '添加设备' }}</h3>
        <form @submit.prevent="saveDevice" class="space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">设备编码 <span class="text-red-500">*</span></label>
              <input v-model="deviceForm.device_code" type="text" required class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">设备名称 <span class="text-red-500">*</span></label>
              <input v-model="deviceForm.device_name" type="text" required class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">IP地址 <span class="text-red-500">*</span></label>
              <input v-model="deviceForm.ip_address" type="text" required class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">端口 <span class="text-red-500">*</span></label>
              <input v-model.number="deviceForm.port" type="number" required class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">协议</label>
              <select v-model="deviceForm.protocol" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
                <option v-for="(label, key) in DEVICE_PROTOCOL_MAP" :key="key" :value="key">{{ label }}</option>
              </select>
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">位置</label>
              <input v-model="deviceForm.location" type="text" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">用户名</label>
              <input v-model="deviceForm.username" type="text" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">密码</label>
              <input v-model="deviceForm.password" type="password" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
          <div class="flex justify-end gap-3 pt-2">
            <button type="button" class="rounded-lg border px-4 py-2 text-sm text-gray-700 hover:bg-gray-50" @click="showAddModal = false">取消</button>
            <button type="submit" class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark">{{ editingDevice ? '保存' : '添加' }}</button>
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
    showAddModal.value = false
    editingDevice.value = null
    loadDevices()
  } catch {}
}

async function confirmDelete(device: Device) {
  if (!confirm(`确定删除设备「${device.device_name}」？`)) return
  try { await deleteDevice(device.id); loadDevices() } catch {}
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
