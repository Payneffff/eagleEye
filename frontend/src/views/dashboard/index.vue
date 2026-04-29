<template>
  <div class="dashboard">
    <h2 class="page-title">系统概览</h2>
    
    <!-- 统计卡片 -->
    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon device">
          <Video />
        </div>
        <div class="stat-info">
          <span class="stat-value">{{ stats.devices.total }}</span>
          <span class="stat-label">设备总数</span>
        </div>
        <div class="stat-status">
          <span class="online">{{ stats.devices.online }} 在线</span>
          <span class="offline">{{ stats.devices.offline }} 离线</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon channel">
          <Monitor />
        </div>
        <div class="stat-info">
          <span class="stat-value">{{ stats.channels.total }}</span>
          <span class="stat-label">通道总数</span>
        </div>
        <div class="stat-status">
          <span class="online">{{ stats.channels.ai_enabled }} AI启用</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon alert">
          <Bell />
        </div>
        <div class="stat-info">
          <span class="stat-value">{{ stats.alerts.today }}</span>
          <span class="stat-label">今日告警</span>
        </div>
        <div class="stat-status">
          <span class="pending">{{ stats.alerts.pending }} 待处理</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon storage">
          <HardDrive />
        </div>
        <div class="stat-info">
          <span class="stat-value">{{ stats.storage.usage_rate }}%</span>
          <span class="stat-label">存储使用</span>
        </div>
        <div class="stat-status">
          <span>{{ stats.storage.used }}GB / {{ stats.storage.total }}GB</span>
        </div>
      </div>
    </div>

    <!-- 实时监控 -->
    <div class="monitor-section">
      <div class="section-header">
        <h3>实时监控</h3>
        <router-link to="/channels" class="view-all">查看全部</router-link>
      </div>
      
      <div class="video-grid">
        <div v-for="i in 4" :key="i" class="video-card">
          <div class="video-placeholder">
            <Video />
            <span>通道 {{ i }}</span>
          </div>
          <div class="video-info">
            <span class="channel-name">摄像头 {{ i }}</span>
            <span class="channel-status online">在线</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 最近告警 -->
    <div class="alert-section">
      <div class="section-header">
        <h3>最近告警</h3>
        <router-link to="/alerts" class="view-all">查看全部</router-link>
      </div>
      
      <div class="alert-list">
        <div v-for="alert in recentAlerts" :key="alert.id" class="alert-item">
          <div class="alert-level" :class="`level-${alert.alert_level}`">
            {{ alert.alert_level === 1 ? '紧急' : alert.alert_level === 2 ? '重要' : '一般' }}
          </div>
          <div class="alert-content">
            <p class="alert-title">{{ alert.alert_title }}</p>
            <p class="alert-time">{{ alert.alert_time }}</p>
          </div>
          <div class="alert-channel">{{ alert.channel_name }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Video, Monitor, Bell, HardDrive } from 'lucide-vue-next'
import type { Alert } from '@/types'

const stats = reactive({
  devices: {
    total: 50,
    online: 48,
    offline: 2
  },
  channels: {
    total: 50,
    ai_enabled: 40
  },
  alerts: {
    today: 12,
    pending: 3
  },
  storage: {
    total: 2000,
    used: 1500,
    usage_rate: 75
  }
})

const recentAlerts = ref<Alert[]>([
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
</script>

<style scoped>
.dashboard {
  padding: 24px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #333;
  margin-bottom: 24px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 24px;
  margin-bottom: 32px;
}

.stat-card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  display: flex;
  align-items: center;
  gap: 16px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.stat-icon.device { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
.stat-icon.channel { background: linear-gradient(135deg, #11998e 0%, #38ef7d 100%); }
.stat-icon.alert { background: linear-gradient(135deg, #fc4a1a 0%, #f7b733 100%); }
.stat-icon.storage { background: linear-gradient(135deg, #2193b0 0%, #6dd5ed 100%); }

.stat-info {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.stat-value {
  font-size: 28px;
  font-weight: 700;
  color: #333;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.stat-status {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12px;
}

.stat-status .online { color: #52c41a; }
.stat-status .offline { color: #ff4d4f; }
.stat-status .pending { color: #faad14; }

.monitor-section,
.alert-section {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-header h3 {
  font-size: 18px;
  font-weight: 600;
  color: #333;
}

.view-all {
  color: #667eea;
  text-decoration: none;
  font-size: 14px;
}

.view-all:hover {
  text-decoration: underline;
}

.video-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.video-card {
  background: #f5f7fa;
  border-radius: 8px;
  overflow: hidden;
}

.video-placeholder {
  aspect-ratio: 16/9;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #999;
  gap: 8px;
}

.video-info {
  padding: 12px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.channel-name {
  font-size: 14px;
  color: #333;
}

.channel-status {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
}

.channel-status.online {
  background: #f6ffed;
  color: #52c41a;
}

.alert-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.alert-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.alert-level {
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.alert-level.level-1 {
  background: #fff1f0;
  color: #ff4d4f;
}

.alert-level.level-2 {
  background: #fff7e6;
  color: #fa8c16;
}

.alert-level.level-3 {
  background: #f6ffed;
  color: #52c41a;
}

.alert-content {
  flex: 1;
}

.alert-title {
  font-size: 14px;
  color: #333;
  margin-bottom: 4px;
}

.alert-time {
  font-size: 12px;
  color: #999;
}

.alert-channel {
  font-size: 14px;
  color: #666;
}
</style>
