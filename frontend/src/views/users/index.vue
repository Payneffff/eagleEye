<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">用户管理</h1>
      <button class="inline-flex items-center gap-2 rounded-lg bg-gradient-to-r from-primary to-secondary px-4 py-2.5 text-sm font-medium text-white shadow-sm hover:shadow-md transition-all" @click="showAddModal = true">
        <Plus class="h-4 w-4" /> 添加用户
      </button>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50/50">
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">用户名</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">昵称</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">邮箱</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">手机号</th>
            <th class="px-5 py-3.5 text-center text-xs font-semibold uppercase tracking-wider text-gray-500">状态</th>
            <th class="px-5 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">创建时间</th>
            <th class="px-5 py-3.5 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="user in userList" :key="user.id" class="transition-colors hover:bg-gray-50/50">
            <td class="px-5 py-4 text-sm font-medium text-gray-900">{{ user.username }}</td>
            <td class="px-5 py-4 text-sm text-gray-700">{{ user.nickname }}</td>
            <td class="px-5 py-4 text-sm text-gray-600">{{ user.email || '-' }}</td>
            <td class="px-5 py-4 text-sm text-gray-600">{{ user.phone || '-' }}</td>
            <td class="px-5 py-4 text-center">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', user.status === 1 ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-600']">
                {{ user.status === 1 ? '启用' : '禁用' }}
              </span>
            </td>
            <td class="px-5 py-4 text-sm text-gray-500">{{ user.created_at }}</td>
            <td class="px-5 py-4 text-right">
              <button class="text-sm text-primary hover:underline mr-3" @click="editUser(user)">编辑</button>
              <button class="text-sm text-danger hover:underline" @click="deleteUser(user.id)">删除</button>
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

const showAddModal = ref(false)
const userList = ref([
  { id: 1, username: 'admin', nickname: '系统管理员', email: 'admin@eagleeye.com', phone: '13800138000', status: 1, created_at: '2026-01-01' },
  { id: 2, username: 'security', nickname: '安全员', email: 'security@eagleeye.com', phone: '13800138001', status: 1, created_at: '2026-01-02' },
  { id: 3, username: 'operator', nickname: '操作员A', email: '', phone: '13800138002', status: 1, created_at: '2026-01-03' },
  { id: 4, username: 'viewer', nickname: '观察员', email: 'viewer@eagleeye.com', phone: '', status: 0, created_at: '2026-01-04' },
])

function editUser(user: any) { console.log('编辑用户', user) }
function deleteUser(id: number) {
  if (confirm('确定删除该用户？')) userList.value = userList.value.filter(u => u.id !== id)
}
</script>
