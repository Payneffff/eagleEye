<template>
  <div class="devices-page">
    <div class="page-header">
      <h2>设备管理</h2>
      <button class="btn-primary" @click="showAddModal = true">
        <Plus />
        添加设备
      </button>
    </div>

    <!-- 搜索筛选 -->
    <div class="filter-bar">
      <input
        v-model="searchKeyword"
        type="text"
        placeholder="搜索设备名称/编码/IP"
        class="search-input"
      />
      <select v-model="filterProtocol" class="filter-select">
        <option value="">全部协议</option>
        <option value="RTSP">RTSP</option>
        <option value="RTMP">RTMP</option>
        <option value="GB28181">GB28181</option>
      </select>
      <select v-model="filterStatus" class="filter-select">
        <option value="-1">全部状态</option>
        <option value="1">在线</option>
        <option value="0">离线</option>
      </select>
    </div>

    <!-- 设备列表 -->
    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th>设备编码</th>
            <th>设备名称</th>
            <th>协议</th>
            <th>厂商</th>
            <th>IP地址</th>
            <th>通道数</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="device in deviceList" :key="device.id">
            <td>{{ device.device_code }}</td>
            <td>{{ device.device_name }}</td>
            <td>{{ device.protocol }}</td>
            <td>{{ device.manufacturer }}</td>
            <td>{{ device.ip_addr }}:{{ device.port }}</td>
            <td>{{ device.channel_count }}</td>
            <td>
              <span class="status-badge" :class="device.online_status === 1 ? 'online' : 'offline'">
                {{ device.online_status === 1 ? '在线' : '离线' }}
              </span>
            </td>
            <td>
              <button class="btn-text" @click="editDevice(device)">编辑</button>
              <button class="btn-text danger" @click="deleteDevice(device.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 分页 -->
    <div class="pagination">
      <button :disabled="page === 1" @click="page--">上一页</button>
      <span>第 {{ page }} 页</span>
      <button @click="page++">下一页</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Plus } from 'lucide-vue-next'
import type { Device } from '@/types'

const searchKeyword = ref('')
const filterProtocol = ref('')
const filterStatus = ref('-1')
const page = ref(1)
const showAddModal = ref(false)

const deviceList = ref<Device[]>([
  {
    id: 1,
    device_code: 'DEV001',
    device_name: '大门摄像头',
    device_type: 1,
    protocol: 'RTSP',
    manufacturer: '海康威视',
    model: 'DS-2CD3T25',
    ip_addr: '192.168.1.100',
    port: 554,
    channel_count: 1,
    online_status: 1,
    ptz_enabled: 1,
    dept_id: 1,
    location: '大门入口',
    status: 1,
    created_at: '2026-01-01'
  },
  {
    id: 2,
    device_code: 'DEV002',
    device_name: '仓库摄像头',
    device_type: 1,
    protocol: 'RTSP',
    manufacturer: '大华',
    model: 'DH-IPC-HFW1230M',
    ip_addr: '192.168.1.101',
    port: 554,
    channel_count: 1,
    online_status: 1,
    ptz_enabled: 0,
    dept_id: 1,
    location: '仓库A区',
    status: 1,
    created_at: '2026-01-01'
  },
  {
    id: 3,
    device_code: 'DEV003',
    device_name: '车间摄像头',
    device_type: 1,
    protocol: 'RTSP',
    manufacturer: '海康威视',
    model: 'DS-2CD3T25',
    ip_addr: '192.168.1.102',
    port: 554,
    channel_count: 1,
    online_status: 0,
    ptz_enabled: 1,
    dept_id: 1,
    location: '生产车间',
    status: 1,
    created_at: '2026-01-01'
  }
])

function editDevice(device: Device) {
  console.log('编辑设备', device)
}

function deleteDevice(id: number) {
  console.log('删除设备', id)
}
</script>

<style scoped>
.devices-page {
  padding: 24px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.page-header h2 {
  font-size: 24px;
  font-weight: 600;
  color: #333;
}

.btn-primary {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
  transition: opacity 0.3s;
}

.btn-primary:hover {
  opacity: 0.9;
}

.filter-bar {
  display: flex;
  gap: 16px;
  margin-bottom: 24px;
}

.search-input {
  flex: 1;
  padding: 10px 16px;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
}

.filter-select {
  padding: 10px 16px;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
  min-width: 120px;
}

.table-container {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.data-table {
  width: 100%;
  border-collapse: collapse;
}

.data-table th,
.data-table td {
  padding: 16px;
  text-align: left;
  border-bottom: 1px solid #f0f0f0;
}

.data-table th {
  background: #fafafa;
  font-weight: 600;
  color: #333;
}

.data-table tr:hover {
  background: #f5f7fa;
}

.status-badge {
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
}

.status-badge.online {
  background: #f6ffed;
  color: #52c41a;
}

.status-badge.offline {
  background: #fff1f0;
  color: #ff4d4f;
}

.btn-text {
  padding: 4px 12px;
  background: none;
  border: none;
  color: #667eea;
  cursor: pointer;
  font-size: 14px;
}

.btn-text.danger {
  color: #ff4d4f;
}

.btn-text:hover {
  text-decoration: underline;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  margin-top: 24px;
}

.pagination button {
  padding: 8px 16px;
  background: #fff;
  border: 1px solid #ddd;
  border-radius: 6px;
  cursor: pointer;
}

.pagination button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
