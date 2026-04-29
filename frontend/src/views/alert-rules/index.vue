<template>
  <div class="alert-rules-page">
    <div class="page-header">
      <h2>告警规则管理</h2>
      <button class="btn-primary" @click="showAddModal = true">
        <Plus />
        新建规则
      </button>
    </div>

    <!-- 规则统计卡片 -->
    <div class="stats-row">
      <div class="stat-card">
        <div class="stat-icon" style="background: linear-gradient(135deg, #667eea, #764ba2)">
          <Settings />
        </div>
        <div class="stat-info">
          <div class="stat-value">{{ ruleList.length }}</div>
          <div class="stat-label">总规则数</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: linear-gradient(135deg, #52c41a, #389e0d)">
          <CheckCircle />
        </div>
        <div class="stat-info">
          <div class="stat-value">{{ enabledCount }}</div>
          <div class="stat-label">已启用</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: linear-gradient(135deg, #faad14, #d48806)">
          <AlertTriangle />
        </div>
        <div class="stat-info">
          <div class="stat-value">{{ detectTypes.length }}</div>
          <div class="stat-label">识别类型</div>
        </div>
      </div>
    </div>

    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th>规则名称</th>
            <th>识别类型</th>
            <th>置信度阈值</th>
            <th>告警级别</th>
            <th>生效时段</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="rule in ruleList" :key="rule.id">
            <td>{{ rule.rule_name }}</td>
            <td>
              <span v-for="(type, idx) in rule.detect_types" :key="idx" class="detect-tag">{{ type }}</span>
            </td>
            <td>{{ (rule.confidence_min * 100).toFixed(0) }}%</td>
            <td>
              <span :class="['level-badge', `level-${rule.alert_level}`]">
                {{ levelNames[rule.alert_level] }}
              </span>
            </td>
            <td>{{ rule.time_start || '00:00' }} - {{ rule.time_end || '23:59' }}</td>
            <td>
              <span class="status-badge" :class="rule.status === 1 ? 'enabled' : 'disabled'">
                {{ rule.status === 1 ? '启用' : '禁用' }}
              </span>
            </td>
            <td>
              <button class="btn-text" @click="editRule(rule)">编辑</button>
              <button class="btn-text danger" @click="deleteRule(rule.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 添加/编辑弹窗 -->
    <div v-if="showAddModal" class="modal-overlay" @click.self="showAddModal = false">
      <div class="modal-content modal-lg">
        <div class="modal-header">
          <h3>{{ editingRule ? '编辑规则' : '新建规则' }}</h3>
          <button class="close-btn" @click="showAddModal = false">&times;</button>
        </div>
        <div class="modal-body">
          <div class="form-row">
            <div class="form-group">
              <label>规则名称 <span class="required">*</span></label>
              <input v-model="form.rule_name" type="text" placeholder="如: 车间入侵检测" />
            </div>
            <div class="form-group">
              <label>告警级别 <span class="required">*</span></label>
              <select v-model="form.alert_level">
                <option :value="1">紧急</option>
                <option :value="2">重要</option>
                <option :value="3">一般</option>
                <option :value="4">提示</option>
              </select>
            </div>
          </div>

          <div class="form-group">
            <label>识别类型 <span class="required">*</span></label>
            <div class="checkbox-group">
              <label v-for="type in detectTypes" :key="type.value" class="checkbox-item">
                <input type="checkbox" :value="type.value" v-model="form.detect_types" />
                {{ type.label }}
              </label>
            </div>
          </div>

          <div class="form-row">
            <div class="form-group">
              <label>置信度阈值</label>
              <input v-model.number="form.confidence_min" type="number" min="0" max="1" step="0.05" />
              <span class="form-hint">0-1之间，推荐0.6-0.8</span>
            </div>
            <div class="form-group">
              <label>生效时段</label>
              <div class="time-range">
                <input v-model="form.time_start" type="time" />
                <span>至</span>
                <input v-model="form.time_end" type="time" />
              </div>
            </div>
          </div>

          <div class="form-section-title">通知配置</div>
          <div class="form-row">
            <div class="form-group">
              <label>站内通知</label>
              <select v-model="form.notify_internal">
                <option :value="1">启用</option>
                <option :value="0">禁用</option>
              </select>
            </div>
            <div class="form-group">
              <label>WebSocket推送</label>
              <select v-model="form.notify_websocket">
                <option :value="1">启用</option>
                <option :value="0">禁用</option>
              </select>
            </div>
          </div>

          <div class="form-group">
            <label>Webhook通知</label>
            <div class="switch-row">
              <select v-model="form.notify_webhook" style="width: auto;">
                <option :value="1">启用</option>
                <option :value="0">禁用</option>
              </select>
              <input v-if="form.notify_webhook === 1" v-model="form.webhook_url" type="text" placeholder="https://your-webhook-url" style="flex: 1; margin-left: 12px;" />
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn-secondary" @click="showAddModal = false">取消</button>
          <button class="btn-primary" @click="saveRule">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { Plus, Settings, CheckCircle, AlertTriangle } from 'lucide-vue-next'

interface AlertRule {
  id: number
  rule_name: string
  detect_types: string[]
  confidence_min: number
  time_start: string
  time_end: string
  alert_level: number
  status: number
}

const showAddModal = ref(false)
const editingRule = ref<AlertRule | null>(null)

const form = reactive({
  rule_name: '',
  detect_types: [] as string[],
  confidence_min: 0.7,
  time_start: '00:00',
  time_end: '23:59',
  alert_level: 2,
  notify_internal: 1,
  notify_websocket: 0,
  webhook_url: ''
})

const levelNames: Record<number, string> = { 1: '紧急', 2: '重要', 3: '一般', 4: '提示' }

const detectTypes = [
  { value: 'person_intrusion', label: '人员入侵' },
  { value: 'helmet_missing', label: '未戴安全帽' },
  { value: 'vest_missing', label: '未穿反光衣' },
  { value: 'vehicle_detection', label: '车辆检测' },
  { value: 'smoke_fire', label: '烟火检测' },
  { value: 'area_occupancy', label: '区域占用' },
  { value: 'loitering', label: '徘徊滞留' },
  { value: 'fall_detection', label: '跌倒检测' }
]

const ruleList = ref<AlertRule[]>([
  {
    id: 1,
    rule_name: '车间区域入侵检测',
    detect_types: ['person_intrusion'],
    confidence_min: 0.75,
    time_start: '08:00',
    time_end: '20:00',
    alert_level: 2,
    status: 1
  },
  {
    id: 2,
    rule_name: '安全规范检查',
    detect_types: ['helmet_missing', 'vest_missing'],
    confidence_min: 0.7,
    time_start: '07:00',
    time_end: '22:00',
    alert_level: 3,
    status: 1
  },
  {
    id: 3,
    rule_name: '烟火预警',
    detect_types: ['smoke_fire'],
    confidence_min: 0.65,
    time_start: '00:00',
    time_end: '23:59',
    alert_level: 1,
    status: 1
  }
])

const enabledCount = computed(() => ruleList.value.filter(r => r.status === 1).length)

function editRule(rule: AlertRule) {
  editingRule.value = rule
  Object.assign(form, {
    rule_name: rule.rule_name,
    detect_types: [...rule.detect_types],
    confidence_min: rule.confidence_min,
    time_start: rule.time_start,
    time_end: rule.time_end,
    alert_level: rule.alert_level,
    notify_internal: 1,
    notify_websocket: 0,
    webhook_url: ''
  })
  showAddModal.value = true
}

function deleteRule(id: number) {
  if (confirm('确定要删除该规则吗？')) {
    ruleList.value = ruleList.value.filter(r => r.id !== id)
  }
}

function saveRule() {
  if (!form.rule_name || form.detect_types.length === 0) {
    alert('请填写必填项')
    return
  }
  showAddModal.value = false
}
</script>

<style scoped>
.alert-rules-page {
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
}

.btn-secondary {
  padding: 10px 20px;
  background: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
}

.stats-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
  margin-bottom: 24px;
}

.stat-card {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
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

.stat-value {
  font-size: 28px;
  font-weight: 700;
  color: #333;
}

.stat-label {
  font-size: 14px;
  color: #999;
  margin-top: 4px;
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

.detect-tag {
  display: inline-block;
  padding: 2px 8px;
  margin: 2px 4px 2px 0;
  background: #e8f0fe;
  color: #1967d2;
  border-radius: 4px;
  font-size: 12px;
}

.level-badge {
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.level-1 { background: #fff1f0; color: #cf1322; }
.level-2 { background: #fff7e6; color: #d46b08; }
.level-3 { background: #e6f7ff; color: #0958d9; }
.level-4 { background: #f6ffed; color: #389e0d; }

.status-badge {
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
}

.status-badge.enabled { background: #f6ffed; color: #52c41a; }
.status-badge.disabled { background: #fff1f0; color: #ff4d4f; }

.btn-text {
  padding: 4px 12px;
  background: none;
  border: none;
  color: #667eea;
  cursor: pointer;
  font-size: 14px;
}

.btn-text.danger { color: #ff4d4f; }
.btn-text:hover { text-decoration: underline; }

.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: #fff;
  border-radius: 12px;
  width: 480px;
  max-height: 85vh;
  overflow-y: auto;
}

.modal-lg { width: 640px; }

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #f0f0f0;
}

.modal-header h3 { font-size: 18px; font-weight: 600; }

.close-btn {
  background: none; border: none; font-size: 24px; cursor: pointer; color: #999;
}

.modal-body { padding: 24px; }

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.form-group { margin-bottom: 18px; }

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #333;
  font-size: 14px;
}

.required { color: #ff4d4f; }

.form-group input,
.form-group select {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
  box-sizing: border-box;
}

.form-group input:focus,
.form-group select:focus {
  outline: none;
  border-color: #667eea;
  box-shadow: 0 0 0 2px rgba(102, 126, 234, 0.1);
}

.form-hint {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
  display: block;
}

.checkbox-group {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.checkbox-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  background: #fafafa;
  border: 1px solid #e8e8e8;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
}

.checkbox-item:hover { border-color: #667eea; }

.time-range {
  display: flex;
  align-items: center;
  gap: 8px;
}

.time-range input[type="time"] {
  flex: 1;
}

.form-section-title {
  font-size: 15px;
  font-weight: 600;
  color: #333;
  margin: 20px 0 16px;
  padding-bottom: 8px;
  border-bottom: 1px solid #f0f0f0;
}

.switch-row {
  display: flex;
  align-items: center;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 16px 24px;
  border-top: 1px solid #f0f0f0;
}
</style>
