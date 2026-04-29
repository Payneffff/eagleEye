<template>
  <div class="channels-page">
    <div class="page-header">
      <h2>通道管理</h2>
    </div>

    <!-- 通道列表 -->
    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th>通道名称</th>
            <th>所属设备</th>
            <th>通道号</th>
            <th>AI识别</th>
            <th>云台控制</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="channel in channelList" :key="channel.id">
            <td>{{ channel.channel_name }}</td>
            <td>设备 {{ channel.device_id }}</td>
            <td>{{ channel.channel_no }}</td>
            <td>
              <span class="status-badge" :class="channel.ai_enabled === 1 ? 'enabled' : 'disabled'">
                {{ channel.ai_enabled === 1 ? '已启用' : '未启用' }}
              </span>
            </td>
            <td>
              <span class="status-badge" :class="channel.ptz_enabled === 1 ? 'enabled' : 'disabled'">
                {{ channel.ptz_enabled === 1 ? '支持' : '不支持' }}
              </span>
            </td>
            <td>
              <span class="status-badge" :class="channel.online_status === 1 ? 'online' : 'offline'">
                {{ channel.online_status === 1 ? '在线' : '离线' }}
              </span>
            </td>
            <td>
              <button class="btn-text" @click="viewChannel(channel)">查看</button>
              <button class="btn-text" @click="configAI(channel)">AI配置</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { Channel } from '@/types'

const channelList = ref<Channel[]>([
  {
    id: 1,
    device_id: 1,
    channel_no: 1,
    channel_name: '大门通道1',
    stream_url: 'rtsp://192.168.1.100:554/live',
    online_status: 1,
    ai_enabled: 1,
    ptz_enabled: 1,
    status: 1
  },
  {
    id: 2,
    device_id: 2,
    channel_no: 1,
    channel_name: '仓库通道1',
    stream_url: 'rtsp://192.168.1.101:554/live',
    online_status: 1,
    ai_enabled: 1,
    ptz_enabled: 0,
    status: 1
  },
  {
    id: 3,
    device_id: 3,
    channel_no: 1,
    channel_name: '车间通道1',
    stream_url: 'rtsp://192.168.1.102:554/live',
    online_status: 0,
    ai_enabled: 0,
    ptz_enabled: 1,
    status: 1
  }
])

function viewChannel(channel: Channel) {
  console.log('查看通道', channel)
}

function configAI(channel: Channel) {
  console.log('配置AI', channel)
}
</script>

<style scoped>
.channels-page {
  padding: 24px;
}

.page-header {
  margin-bottom: 24px;
}

.page-header h2 {
  font-size: 24px;
  font-weight: 600;
  color: #333;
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

.status-badge.online,
.status-badge.enabled {
  background: #f6ffed;
  color: #52c41a;
}

.status-badge.offline,
.status-badge.disabled {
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

.btn-text:hover {
  text-decoration: underline;
}
</style>
