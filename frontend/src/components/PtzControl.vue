<template>
  <div class="ptz-control">
    <div class="ptz-header">
      <h4>云台控制</h4>
      <span v-if="status" class="ptz-status" :class="{ success: status === 'ok', error: status !== 'ok' }">
        {{ statusText }}
      </span>
    </div>

    <!-- 方向控制 -->
    <div class="direction-pad">
      <button
        class="dir-btn dir-up"
        @mousedown="startCommand('up')"
        @mouseup="stopCommand"
        @mouseleave="stopCommand"
        @touchstart.prevent="startCommand('up')"
        @touchend.prevent="stopCommand"
      >
        <ChevronUp :size="24" />
      </button>
      <div class="dir-middle">
        <button
          class="dir-btn dir-left"
          @mousedown="startCommand('left')"
          @mouseup="stopCommand"
          @mouseleave="stopCommand"
          @touchstart.prevent="startCommand('left')"
          @touchend.prevent="stopCommand"
        >
          <ChevronLeft :size="24" />
        </button>
        <button
          class="dir-btn dir-center"
          @click="sendCommand({ action: 'stop' })"
          title="停止"
        >
          <Square :size="16" />
        </button>
        <button
          class="dir-btn dir-right"
          @mousedown="startCommand('right')"
          @mouseup="stopCommand"
          @mouseleave="stopCommand"
          @touchstart.prevent="startCommand('right')"
          @touchend.prevent="stopCommand"
        >
          <ChevronRight :size="24" />
        </button>
      </div>
      <button
        class="dir-btn dir-down"
        @mousedown="startCommand('down')"
        @mouseup="stopCommand"
        @mouseleave="stopCommand"
        @touchstart.prevent="startCommand('down')"
        @touchend.prevent="stopCommand"
      >
        <ChevronDown :size="24" />
      </button>
    </div>

    <!-- 变焦控制 -->
    <div class="zoom-control">
      <span class="control-label">变焦</span>
      <div class="zoom-buttons">
        <button class="zoom-btn" @click="sendCommand({ action: 'zoom_in', speed: zoomSpeed })" title="放大+">
          <ZoomIn :size="18" />
        </button>
        <input
          type="range"
          v-model.number="zoomSpeed"
          min="1"
          max="10"
          class="speed-slider"
        />
        <button class="zoom-btn" @click="sendCommand({ action: 'zoom_out', speed: zoomSpeed })" title="缩小-">
          <ZoomOut :size="18" />
        </button>
      </div>
    </div>

    <!-- 焦距控制 -->
    <div class="focus-control">
      <span class="control-label">焦距</span>
      <div class="zoom-buttons">
        <button class="zoom-btn" @click="sendCommand({ action: 'focus_near', speed: focusSpeed })" title="焦距近">
          <MoveHorizontal :size="18" />
        </button>
        <input
          type="range"
          v-model.number="focusSpeed"
          min="1"
          max="10"
          class="speed-slider"
        />
        <button class="zoom-btn" @click="sendCommand({ action: 'focus_far', speed: focusSpeed })" title="焦距远">
          <MoveHorizontal :size="18" style="transform: scaleX(-1)" />
        </button>
      </div>
    </div>

    <!-- 预置位 -->
    <div class="preset-section">
      <div class="preset-header">
        <span class="control-label">预置位</span>
        <button class="add-preset-btn" @click="showAddPreset = true" title="添加预置位">
          <Plus :size="14" />
        </button>
      </div>
      <div class="preset-list">
        <button
          v-for="preset in presets"
          :key="preset.preset_no"
          class="preset-item"
          @click="callPreset(preset.preset_no)"
          :title="'调用 ' + preset.name"
        >
          <MapPin :size="14" />
          <span>{{ preset.name }}</span>
          <button
            class="delete-preset"
            @click.stop="deletePreset(preset.preset_no)"
            title="删除"
          >
            <X :size="12" />
          </button>
        </button>
        <div v-if="presets.length === 0" class="no-preset">暂无预置位</div>
      </div>
    </div>

    <!-- 添加预置位弹窗 -->
    <div v-if="showAddPreset" class="modal-overlay" @click.self="showAddPreset = false">
      <div class="modal-content-sm">
        <div class="modal-header">
          <h4>添加预置位</h4>
          <button class="close-btn" @click="showAddPreset = false">&times;</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>预置位编号</label>
            <input v-model.number="newPresetNo" type="number" min="1" max="255" placeholder="1-255" />
          </div>
          <div class="form-group">
            <label>名称</label>
            <input v-model="newPresetName" type="text" placeholder="如: 大门口" />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn-secondary" @click="showAddPreset = false">取消</button>
          <button class="btn-primary" @click="savePreset">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  ChevronUp, ChevronDown, ChevronLeft, ChevronRight,
  Square, ZoomIn, ZoomOut, MoveHorizontal,
  MapPin, Plus, X
} from 'lucide-vue-next'

interface Props {
  channelId?: number
}

const props = withDefaults(defineProps<Props>(), {
  channelId: 0
})

const emit = defineEmits<{
  (e: 'command', command: any): void
}>()

const status = ref('')
const statusText = ref('')
const zoomSpeed = ref(5)
const focusSpeed = ref(5)
const showAddPreset = ref(false)
const newPresetNo = ref(1)
const newPresetName = ref('')

let commandTimer: ReturnType<typeof setTimeout> | null = null

interface Preset {
  preset_no: number
  name: string
}

const presets = ref<Preset[]>([
  { preset_no: 1, name: '大门口' },
  { preset_no: 2, name: '停车场入口' },
  { preset_no: 3, name: '仓库区域' }
])

function startCommand(direction: string) {
  const actionMap: Record<string, string> = {
    up: 'up',
    down: 'down',
    left: 'left',
    right: 'right'
  }

  sendCommand({
    action: actionMap[direction],
    speed: 5
  })

  // 持续发送（长按）
  commandTimer = setInterval(() => {
    sendCommand({
      action: actionMap[direction],
      speed: 5
    })
  }, 200)
}

function stopCommand() {
  if (commandTimer) {
    clearInterval(commandTimer)
    commandTimer = null
  }
  sendCommand({ action: 'stop' })
}

async function sendCommand(cmd: any) {
  try {
    const res = await fetch(`/api/v1/channels/${props.channelId}/ptz/direction`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`
      },
      body: JSON.stringify(cmd)
    })

    const data = await res.json()
    if (data.code === 200) {
      status.value = 'ok'
      statusText.value = ''
    } else {
      status.value = 'error'
      statusText.value = data.message || '操作失败'
    }
  } catch (e) {
    status.value = 'error'
    statusText.value = '网络错误'
  }

  emit('command', cmd)

  setTimeout(() => {
    status.value = ''
    statusText.value = ''
  }, 1500)
}

async function callPreset(no: number) {
  await fetch(`/api/v1/channels/${props.channelId}/ptz/presets/${no}/call`, {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${localStorage.getItem('token')}`
    }
  })
  emit('command', { action: 'call_preset', preset_no: no })
}

async function deletePreset(no: number) {
  if (!confirm(`确定删除预置位 ${no} 吗？`)) return

  await fetch(`/api/v1/channels/${props.channelId}/ptz/presets/${no}`, {
    method: 'DELETE',
    headers: {
      Authorization: `Bearer ${localStorage.getItem('token')}`
    }
  })
  presets.value = presets.value.filter(p => p.preset_no !== no)
}

async function savePreset() {
  if (!newPresetNo.value || !newPresetName.value) {
    alert('请填写完整信息')
    return
  }

  await fetch(`/api/v1/channels/${props.channelId}/ptz/presets`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${localStorage.getItem('token')}`
    },
    body: JSON.stringify({
      preset_no: newPresetNo.value,
      name: newPresetName.value
    })
  })

  presets.value.push({
    preset_no: newPresetNo.value,
    name: newPresetName.value
  })

  showAddPreset.value = false
  newPresetNo.value = presets.value.length + 1
  newPresetName.value = ''
}
</script>

<style scoped>
.ptz-control {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 -2px 12px rgba(0, 0, 0, 0.08);
  margin-top: -4px;
}

.ptz-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.ptz-header h4 {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.ptz-status {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
}

.ptz-status.success { background: #f6ffed; color: #52c41a; }
.ptz-status.error { background: #fff1f0; color: #ff4d4f; }

.direction-pad {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  margin-bottom: 20px;
}

.dir-btn {
  width: 52px;
  height: 42px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f8f9fa, #e9ecef);
  border: 1px solid #dee2e6;
  border-radius: 8px;
  color: #495057;
  cursor: pointer;
  transition: all 0.15s;
  user-select: none;
  -webkit-user-select: none;
  -webkit-tap-highlight-color: transparent;
}

.dir-btn:hover,
.dir-btn:active {
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: #fff;
  border-color: #667eea;
  transform: scale(0.96);
}

.dir-btn.dir-center {
  width: 40px;
  height: 40px;
  background: #fff1f0;
  border-color: #ffa39e;
  color: #cf1322;
}

.dir-btn.dir-center:hover {
  background: #ff4d4f;
  color: #fff;
  border-color: #ff4d4f;
}

.dir-middle {
  display: flex;
  align-items: center;
  gap: 6px;
}

.zoom-control,
.focus-control {
  margin-bottom: 16px;
}

.control-label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  color: #666;
  margin-bottom: 8px;
}

.zoom-buttons {
  display: flex;
  align-items: center;
  gap: 10px;
}

.zoom-btn {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  border: 1px solid #ddd;
  border-radius: 8px;
  color: #555;
  cursor: pointer;
  transition: all 0.15s;
}

.zoom-btn:hover {
  background: #667eea;
  color: #fff;
  border-color: #667eea;
}

.speed-slider {
  flex: 1;
  height: 4px;
  -webkit-appearance: none;
  appearance: none;
  background: #e8e8e8;
  border-radius: 2px;
  outline: none;
}

.speed-slider::-webkit-slider-thumb {
  -webkit-appearance: none;
  appearance: none;
  width: 16px;
  height: 16px;
  background: #667eea;
  border-radius: 50%;
  cursor: pointer;
  transition: transform 0.15s;
}

.speed-slider::-webkit-slider-thumb:hover {
  transform: scale(1.2);
}

.preset-section {
  border-top: 1px solid #f0f0f0;
  padding-top: 16px;
}

.preset-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.add-preset-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  background: #f0f2ff;
  border: 1px solid #d6d9f7;
  border-radius: 6px;
  color: #667eea;
  cursor: pointer;
  transition: all 0.15s;
}

.add-preset-btn:hover {
  background: #667eea;
  color: #fff;
  border-color: #667eea;
}

.preset-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.preset-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: #fafafa;
  border: 1px solid #e8e8e8;
  border-radius: 6px;
  font-size: 13px;
  color: #555;
  cursor: pointer;
  transition: all 0.15s;
}

.preset-item:hover {
  background: #e8f0fe;
  border-color: #667eea;
  color: #667eea;
}

.delete-preset {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  background: none;
  border: none;
  color: #ccc;
  cursor: pointer;
  border-radius: 4px;
  padding: 0;
  margin-left: 4px;
}

.delete-preset:hover {
  background: #fff1f0;
  color: #ff4d4f;
}

.no-preset {
  width: 100%;
  text-align: center;
  padding: 16px;
  color: #999;
  font-size: 13px;
}

.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content-sm {
  background: #fff;
  border-radius: 12px;
  width: 360px;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
}

.modal-header h4 {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}

.close-btn {
  background: none;
  border: none;
  font-size: 22px;
  cursor: pointer;
  color: #999;
}

.modal-body { padding: 20px; }

.form-group { margin-bottom: 14px; }

.form-group label {
  display: block;
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 500;
  color: #555;
}

.form-group input {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
  box-sizing: border-box;
}

.form-group input:focus {
  outline: none;
  border-color: #667eea;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 14px 20px;
  border-top: 1px solid #f0f0f0;
}

.btn-primary {
  padding: 8px 18px;
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: #fff;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
}

.btn-secondary {
  padding: 8px 18px;
  background: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
}
</style>
