<template>
  <div class="settings-page">
    <div class="page-header">
      <h2>系统设置</h2>
    </div>

    <div class="settings-grid">
      <div class="setting-card">
        <h3>基本设置</h3>
        <div class="form-group">
          <label>系统名称</label>
          <input type="text" value="EagleEye 安防监控系统" />
        </div>
        <div class="form-group">
          <label>系统Logo</label>
          <div class="logo-upload">
            <img src="/vite.svg" alt="logo" />
            <button class="btn-text">更换Logo</button>
          </div>
        </div>
      </div>

      <div class="setting-card">
        <h3>存储设置</h3>
        <div class="form-group">
          <label>录像存储路径</label>
          <input type="text" value="/data/recordings" />
        </div>
        <div class="form-group">
          <label>存储保留天数</label>
          <input type="number" value="30" />
        </div>
        <div class="form-group">
          <label>告警截图存储路径</label>
          <input type="text" value="/data/snapshots" />
        </div>
      </div>

      <div class="setting-card">
        <h3>AI设置</h3>
        <div class="form-group">
          <label>默认置信度阈值</label>
          <input type="number" value="0.5" step="0.1" min="0" max="1" />
        </div>
        <div class="form-group">
          <label>检测间隔(秒)</label>
          <input type="number" value="1" />
        </div>
        <div class="form-group">
          <label>告警抑制时间(秒)</label>
          <input type="number" value="60" />
        </div>
      </div>

      <div class="setting-card">
        <h3>通知设置</h3>
        <div class="form-group checkbox">
          <input type="checkbox" id="notify_websocket" checked />
          <label for="notify_websocket">启用WebSocket实时推送</label>
        </div>
        <div class="form-group checkbox">
          <input type="checkbox" id="notify_email" />
          <label for="notify_email">启用邮件通知</label>
        </div>
        <div class="form-group checkbox">
          <input type="checkbox" id="notify_sms" />
          <label for="notify_sms">启用短信通知</label>
        </div>
      </div>
    </div>

    <div class="form-actions">
      <button class="btn-primary">保存设置</button>
      <button class="btn-default">重置</button>
    </div>
  </div>
</template>

<style scoped>
.settings-page {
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

.settings-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 24px;
  margin-bottom: 24px;
}

.setting-card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.setting-card h3 {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  color: #333;
  font-size: 14px;
}

.form-group input[type="text"],
.form-group input[type="number"] {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
}

.form-group.checkbox {
  display: flex;
  align-items: center;
  gap: 8px;
}

.form-group.checkbox label {
  margin-bottom: 0;
}

.logo-upload {
  display: flex;
  align-items: center;
  gap: 16px;
}

.logo-upload img {
  width: 64px;
  height: 64px;
}

.btn-text {
  padding: 6px 12px;
  background: none;
  border: 1px solid #ddd;
  border-radius: 6px;
  color: #667eea;
  cursor: pointer;
  font-size: 14px;
}

.form-actions {
  display: flex;
  gap: 16px;
}

.btn-primary {
  padding: 12px 32px;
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

.btn-default {
  padding: 12px 32px;
  background: #fff;
  color: #666;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
}
</style>
