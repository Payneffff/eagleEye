<template>
  <div class="users-page">
    <div class="page-header">
      <h2>用户管理</h2>
      <button class="btn-primary" @click="showAddModal = true">
        <Plus />
        添加用户
      </button>
    </div>

    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th>用户名</th>
            <th>昵称</th>
            <th>邮箱</th>
            <th>手机号</th>
            <th>状态</th>
            <th>创建时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in userList" :key="user.id">
            <td>{{ user.username }}</td>
            <td>{{ user.nickname }}</td>
            <td>{{ user.email }}</td>
            <td>{{ user.phone }}</td>
            <td>
              <span class="status-badge" :class="user.status === 1 ? 'enabled' : 'disabled'">
                {{ user.status === 1 ? '启用' : '禁用' }}
              </span>
            </td>
            <td>{{ user.created_at }}</td>
            <td>
              <button class="btn-text" @click="editUser(user)">编辑</button>
              <button class="btn-text danger" @click="deleteUser(user.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Plus } from 'lucide-vue-next'
import type { UserInfo } from '@/types'

const showAddModal = ref(false)

const userList = ref<(UserInfo & { email: string; phone: string; status: number; created_at: string })[]>([
  {
    id: 1,
    username: 'admin',
    nickname: '管理员',
    email: 'admin@example.com',
    phone: '13800138000',
    avatar: '',
    status: 1,
    created_at: '2026-01-01'
  },
  {
    id: 2,
    username: 'operator',
    nickname: '操作员',
    email: 'operator@example.com',
    phone: '13800138001',
    avatar: '',
    status: 1,
    created_at: '2026-01-02'
  },
  {
    id: 3,
    username: 'viewer',
    nickname: '观察员',
    email: 'viewer@example.com',
    phone: '13800138002',
    avatar: '',
    status: 1,
    created_at: '2026-01-03'
  }
])

function editUser(user: any) {
  console.log('编辑用户', user)
}

function deleteUser(id: number) {
  console.log('删除用户', id)
}
</script>

<style scoped>
.users-page {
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

.btn-text.danger {
  color: #ff4d4f;
}

.btn-text:hover {
  text-decoration: underline;
}
</style>
