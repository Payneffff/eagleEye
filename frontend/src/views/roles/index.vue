<template>
  <div class="roles-page">
    <div class="page-header">
      <h2>角色管理</h2>
      <button class="btn-primary" @click="showAddModal = true">
        <Plus />
        添加角色
      </button>
    </div>

    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th>角色名称</th>
            <th>角色标识</th>
            <th>状态</th>
            <th>描述</th>
            <th>创建时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="role in roleList" :key="role.id">
            <td>{{ role.role_name }}</td>
            <td><code>{{ role.role_key }}</code></td>
            <td>
              <span class="status-badge" :class="role.status === 1 ? 'enabled' : 'disabled'">
                {{ role.status === 1 ? '启用' : '禁用' }}
              </span>
            </td>
            <td>{{ role.remark || '-' }}</td>
            <td>{{ role.created_at }}</td>
            <td>
              <button class="btn-text" @click="editRole(role)">编辑</button>
              <button class="btn-text warning" @click="showPermissions(role)">权限</button>
              <button class="btn-text danger" @click="deleteRole(role.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 添加/编辑弹窗 -->
    <div v-if="showAddModal" class="modal-overlay" @click.self="showAddModal = false">
      <div class="modal-content">
        <div class="modal-header">
          <h3>{{ editingRole ? '编辑角色' : '添加角色' }}</h3>
          <button class="close-btn" @click="showAddModal = false">&times;</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>角色名称 <span class="required">*</span></label>
            <input v-model="form.role_name" type="text" placeholder="请输入角色名称" />
          </div>
          <div class="form-group">
            <label>角色标识 <span class="required">*</span></label>
            <input v-model="form.role_key" type="text" placeholder="如: admin, operator" />
          </div>
          <div class="form-group">
            <label>状态</label>
            <select v-model="form.status">
              <option :value="1">启用</option>
              <option :value="0">禁用</option>
            </select>
          </div>
          <div class="form-group">
            <label>描述</label>
            <textarea v-model="form.remark" placeholder="请输入角色描述"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn-secondary" @click="showAddModal = false">取消</button>
          <button class="btn-primary" @click="saveRole">确定</button>
        </div>
      </div>
    </div>

    <!-- 权限配置弹窗 -->
    <div v-if="showPermModal" class="modal-overlay" @click.self="showPermModal = false">
      <div class="modal-content modal-lg">
        <div class="modal-header">
          <h3>权限配置 - {{ currentRole?.role_name }}</h3>
          <button class="close-btn" @click="showPermModal = false">&times;</button>
        </div>
        <div class="modal-body">
          <div class="perm-tree">
            <div v-for="menu in permissionTree" :key="menu.id" class="perm-node">
              <label class="perm-label">
                <input type="checkbox" :checked="true" />
                {{ menu.menu_name }}
              </label>
              <div v-if="menu.children?.length" class="perm-children">
                <label v-for="child in menu.children" :key="child.id" class="perm-label child">
                  <input type="checkbox" :checked="true" />
                  {{ child.menu_name }}
                </label>
              </div>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn-secondary" @click="showPermModal = false">关闭</button>
          <button class="btn-primary" @click="savePermissions">保存权限</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Plus } from 'lucide-vue-next'

interface Role {
  id: number
  role_name: string
  role_key: string
  status: number
  remark: string
  created_at: string
}

const showAddModal = ref(false)
const showPermModal = ref(false)
const editingRole = ref<Role | null>(null)
const currentRole = ref<Role | null>(null)

const form = reactive({
  role_name: '',
  role_key: '',
  status: 1,
  remark: ''
})

const roleList = ref<Role[]>([
  { id: 1, role_name: '超级管理员', role_key: 'admin', status: 1, remark: '拥有所有权限', created_at: '2026-01-01' },
  { id: 2, role_name: '安全员', role_key: 'security', status: 1, remark: '负责告警处理', created_at: '2026-01-02' },
  { id: 3, role_name: '操作员', role_key: 'operator', status: 1, remark: '日常操作人员', created_at: '2026-01-03' },
  { id: 4, role_name: '观察员', role_key: 'viewer', status: 0, remark: '只读权限', created_at: '2026-01-04' }
])

const permissionTree = ref([
  { id: 1, menu_name: '首页', children: [] },
  { id: 2, menu_name: '设备管理', children: [
    { id: 21, menu_name: '设备列表' },
    { id: 22, menu_name: '通道管理' }
  ]},
  { id: 3, menu_name: '告警中心', children: [
    { id: 31, menu_name: '告警记录' },
    { id: 32, menu_name: '告警规则' }
  ]},
  { id: 4, menu_name: '系统管理', children: [
    { id: 41, menu_name: '用户管理' },
    { id: 42, menu_name: '角色管理' },
    { id: 43, menu_name: '系统设置' }
  ]}
])

function editRole(role: Role) {
  editingRole.value = role
  Object.assign(form, {
    role_name: role.role_name,
    role_key: role.role_key,
    status: role.status,
    remark: role.remark
  })
  showAddModal.value = true
}

function deleteRole(id: number) {
  if (confirm('确定要删除该角色吗？')) {
    roleList.value = roleList.value.filter(r => r.id !== id)
  }
}

function showPermissions(role: Role) {
  currentRole.value = role
  showPermModal.value = true
}

function saveRole() {
  if (!form.role_name || !form.role_key) {
    alert('请填写必填项')
    return
  }
  showAddModal.value = false
}

function savePermissions() {
  showPermModal.value = false
}
</script>

<style scoped>
.roles-page {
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

.btn-secondary {
  padding: 10px 20px;
  background: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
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

.data-table code {
  background: #f0f2f5;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 13px;
  color: #667eea;
}

.status-badge {
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
}

.status-badge.enabled {
  background: #f6ffed;
  color: #52c41a;
}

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

.btn-text.warning {
  color: #faad14;
}

.btn-text.danger {
  color: #ff4d4f;
}

.btn-text:hover {
  text-decoration: underline;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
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
  max-height: 80vh;
  overflow-y: auto;
}

.modal-lg {
  width: 600px;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #f0f0f0;
}

.modal-header h3 {
  font-size: 18px;
  font-weight: 600;
}

.close-btn {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  color: #999;
}

.modal-body {
  padding: 24px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #333;
  font-size: 14px;
}

.required {
  color: #ff4d4f;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
  box-sizing: border-box;
}

.form-group input:focus,
.form-group select:focus,
.form-group textarea:focus {
  outline: none;
  border-color: #667eea;
  box-shadow: 0 0 0 2px rgba(102, 126, 234, 0.1);
}

.form-group textarea {
  min-height: 80px;
  resize: vertical;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 16px 24px;
  border-top: 1px solid #f0f0f0;
}

.perm-tree {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.perm-node {
  padding: 12px;
  background: #fafafa;
  border-radius: 8px;
}

.perm-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
  cursor: pointer;
}

.perm-label.child {
  font-weight: normal;
  padding-left: 20px;
  margin-top: 8px;
}

.perm-children {
  margin-top: 8px;
}
</style>
