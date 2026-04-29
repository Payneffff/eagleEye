<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">设备管理</h1>
      <button
        class="inline-flex items-center gap-2 rounded-lg bg-gradient-to-r from-primary to-secondary px-4 py-2.5 text-sm font-medium text-white shadow-sm hover:shadow-md transition-all"
        @click="showAddModal = true"
      >
        <Plus class="h-4 w-4" />
        添加设备
      </button>
    </div>

    <div class="flex items-center gap-3">
      <div class="relative flex-1">
        <Search class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
        <input
          v-model="searchKeyword"
          type="text"
          placeholder="搜索设备名称 / 编码 / IP..."
          class="w-full rounded-lg border border-gray-200 bg-white pl-10 pr-4 py-2.5 text-sm outline-none transition-colors focus:border-primary focus:ring-2 focus:ring-primary/20"
        />
      </div>
      <select v-model="filterProtocol" class="rounded-lg border border-gray-200 bg-white px-4 py-2.5 text-sm outline-none focus:border-primary">
        <option value="">全部协议</option>
        <option value="RTSP">RTSP</option>
        <option value="ONVIF">ONVIF</option>
        <option value="GB28181">GB28181</option>
        <option value="Hikvision">海康SDK</option>
        <option value="Dahua">大华SDK</option>
      </select>
      <select v-model="filterStatus" class="rounded-lg border border-gray-200 bg-white px-4 py-2.5 text-sm outline-none focus:border-primary">
        <option value="-1">全部状态</option>
        <option value="1">在线</option>
        <option value="0">离线</option>
      </select>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50/50">
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">设备编码</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">设备名称</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">协议</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">厂商</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">IP地址</th>
            <th class="px-5 py-3.5 text-center text-xs font-semibold uppercase tracking-wider text-gray-500">通道数</th>
            <th class="px-5 py-3.5 text-center text-xs font-semibold uppercase tracking-wider text-gray-500">状态</th>
            <th class="px-5 py-3.5 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="device in deviceList" :key="device.id" class="transition-colors hover:bg-gray-50/50">
            <td class="px-5 py-4 text-sm font-mono text-gray-900">{{ device.device_code }}</td>
            <td class="px-5 py-4 text-sm font-medium text-gray-900">{{ device.device_name }}</td>
            <td class="px-5 py-4">
              <span class="inline-flex items-center rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-medium text-blue-700">{{ device.protocol }}</span>
            </td>
            <td class="px-5 py-4 text-sm text-gray-600">{{ device.manufacturer }}</td>
            <td class="px-5 py-4 text-sm font-mono text-gray-600">{{ device.ip_addr }}:{{ device.port }}</td>
            <td class="px-5 py-4 text-center text-sm font-medium text-gray-900">{{ device.channel_count }}</td>
            <td class="px-5 py-4 text-center">
              <span
                :class="[
                  'inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium',
                  device.online_status === 1
                    ? 'bg-green-50 text-green-700'
                    : 'bg-red-50 text-red-600'
                ]"
              >
                <span :class="['h-1.5 w-1.5 rounded-full', device.online_status === 1 ? 'bg-green-500' : 'bg-red-500']"></span>
                {{ device.online_status === 1 ? '在线' : '离线' }}
              </span>
            </td>
            <td class="px-5 py-4 text-right">
              <button class="text-sm text-primary hover:text-primary-dark transition-colors mr-3" @click="editDevice(device)">编辑</button>
              <button class="text-sm text-danger hover:text-red-700 transition-colors" @click="deleteDevice(device.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="flex items-center justify-between">
      <p class="text-sm text-gray-500">共 {{ deviceList.length }} 条记录</p>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-lg border px-3 py-1.5 text-sm disabled:opacity-40" @click="page--">上一页</button>
        <span class="text-sm text-gray-600">第 {{ page }} 页</span>
        <button class="rounded-lg border px-3 py-1.5 text-sm hover:bg-gray-50 transition-colors" @click="page++">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Plus, Search } from 'lucide-vue-next'

const searchKeyword = ref('')
const filterProtocol = ref('')
const filterStatus = ref('-1')
const page = ref(1)
const showAddModal = ref(false)

const deviceList = ref([
  { id: 1, device_code: 'DEV001', device_name: '大门摄像头', protocol: 'RTSP', manufacturer: '海康威视', model: 'DS-2CD3T25', ip_addr: '192.168.1.100', port: 554, channel_count: 1, online_status: 1 },
  { id: 2, device_code: 'DEV002', device_name: '仓库摄像头', protocol: 'RTSP', manufacturer: '大华', model: 'DH-IPC-HFW1230M', ip_addr: '192.168.1.101', port: 554, channel_count: 1, online_status: 1 },
  { id: 3, device_code: 'DEV003', device_name: '车间摄像头', protocol: 'Hikvision', manufacturer: '海康威视', model: 'DS-2CD3T47', ip_addr: '192.168.1.102', port: 8000, channel_count: 4, online_status: 0 },
  { id: 4, device_code: 'DEV004', device_name: '停车场入口', protocol: 'ONVIF', manufacturer: '宇视', model: 'IPC-BF56', ip_addr: '192.168.1.103', port: 554, channel_count: 2, online_status: 1 },
])

function editDevice(device: any) {
  console.log('编辑设备', device)
}

function deleteDevice(id: number) {
  if (confirm('确定要删除该设备吗？')) {
    deviceList.value = deviceList.value.filter(d => d.id !== id)
  }
}
</script>
