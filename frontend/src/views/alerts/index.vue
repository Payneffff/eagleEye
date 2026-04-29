<template>
  <div class="alerts-page">
    <div class="page-header">
      <h2>告警中心</h2>
    </div>

    <!-- 告警统计 -->
    <div class="alert-stats">
      <div class="stat-item urgent">
        <span class="stat-number">3</span>
        <span class="stat-label">紧急告警</span>
      </div>
      <div class="stat-item important">
        <span class="stat-number">8</span>
        <span class="stat-label">重要告警</span>
      </div>
      <div class="stat-item normal">
        <span class="stat-number">15</span>
        <span class="stat-label">一般告警</span>
      </div>
      <div class="stat-item pending">
        <span class="stat-number">5</span>
        <span class="stat-label">待处理</span>
      </div>
    </div>

    <!-- 告警列表 -->
    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th>告警编号</th>
            <th>告警类型</th>
            <th>告警级别</th>
            <th>通道</th>
            <th>置信度</th>
            <th>告警时间</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="alert in alertList" :key="alert.id">
            <td>{{ alert.alert_no }}</td>
            <td>{{ getAlertTypeName(alert.alert_type) }}</td>
            <td>
              <span class="level-badge" :class="`level-${alert.alert_level}`">
                {{ alert.alert_level === 1 ? '紧急' : alert.alert_level === 2 ? '重要' : '一般' }}
              </span>
            </td>
            <td>{{ alert.channel_name }}</td>
            <td>{{ (alert.confidence * 100).toFixed(1) }}%</td>
            <td>{{ alert.alert_time }}</td>
            <td>
              <span class="status-badge" :class="`status-${alert.status}`">
                {{ alert.status === 0 ? '未处理' : alert.status === 1 ? '处理中' : '已处理' }}
              </span>
            </td>
            <td>
              <button class="btn-text" @click="viewAlert(alert)">查看</button>
              <button class="btn-text" @click="handleAlert(alert.id)">处理</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { Alert } from '@/types'

const alertList = ref<Alert[]>([
  {
    id: 1,
    alert_no: 'ALT-20260429-001',
    channel_id: 1,
    channel_name: '大门通道1',
    device_name: '大门摄像头',
    alert_type: 'person_intrusion',
    alert_level: 2,
    alert_title: '检测到人员入侵',
    alert_content: '在检测区域内发现人员',
    confidence: 0.95,
    snapshot_url: '',
    status: 0,
    alert_time: '2026-04-29 14:30:25'
  },
  {
    id: 2,
    alert_no: 'ALT-20260429-002',
    channel_id: 2,
    channel_name: '仓库通道1',
    device_name: '仓库摄像头',
    alert_type: 'helmet_missing',
    alert_level: 1,
    alert_title: '未佩戴安全帽',
    alert_content: '检测到人员未佩戴安全帽',
    confidence: 0.88,
    snapshot_url: '',
    status: 0,
    alert_time: '2026-04-29 14:25:10'
  },
  {
    id: 3,
    alert_no: 'ALT-20260429-003',
    channel_id: 3,
    channel_name: '车间通道1',
    device_name: '车间摄像头',
    alert_type: 'vest_missing',
    alert_level: 2,
    alert_title: '未穿反光衣',
    alert_content: '检测到人员未穿反光衣',
    confidence: 0.92,
    snapshot_url: '',
    status: 1,
    alert_time: '2026-04-29 14:20:05'
  }
])

const alertTypeMap: Record<string, string> = {
  person_intrusion: '人员入侵',
  helmet_missing: '未戴安全帽',
  vest_missing: '未穿反光衣',
  vehicle_intrusion: '车辆入侵',
  fire_detected: '火灾检测',
  gather_detected: '人员聚集'
}

function getAlertTypeName(type: string): string {
  return alertTypeMap[type] || type
}

function viewAlert(alert: Alert) {
  console.log('查看告警', alert)
}

function handleAlert(id: number) {
  console.log('处理告警', id)
}
</script>

<style scoped>
.alerts-page {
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

.alert-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}

.stat-item {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.stat-item.urgent .stat-number { color: #ff4d4f; }
.stat-item.important .stat-number { color: #fa8c16; }
.stat-item.normal .stat-number { color: #52c41a; }
.stat-item.pending .stat-number { color: #1890ff; }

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

.level-badge {
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.level-badge.level-1 {
  background: #fff1f0;
  color: #ff4d4f;
}

.level-badge.level-2 {
  background: #fff7e6;
  color: #fa8c16;
}

.level-badge.level-3 {
  background: #f6ffed;
  color: #52c41a;
}

.status-badge {
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
}

.status-badge.status-0 {
  background: #fff1f0;
  color: #ff4d4f;
}

.status-badge.status-1 {
  background: #e6f7ff;
  color: #1890ff;
}

.status-badge.status-2 {
  background: #f6ffed;
  color: #52c41a;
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
