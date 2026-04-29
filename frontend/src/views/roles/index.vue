<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">角色管理</h1>
      <button class="inline-flex items-center gap-2 rounded-lg bg-gradient-to-r from-primary to-secondary px-4 py-2.5 text-sm font-medium text-white shadow-sm hover:shadow-md transition-all" @click="showAddModal = true">
        <Plus class="h-4 w-4" /> 添加角色
      </button>
    </div>

    <div class="grid gap-5 lg:grid-cols-2 xl:grid-cols-3">
      <div v-for="role in roleList" :key="role.id" class="group rounded-xl border bg-white p-5 shadow-sm transition-all hover:shadow-md">
        <div class="flex items-start justify-between">
          <div>
            <h3 class="text-lg font-semibold text-gray-900">{{ role.role_name }}</h3>
            <code class="mt-1 text-xs text-primary/70">{{ role.role_key }}</code>
          </div>
          <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', role.status === 1 ? 'bg-green-50 text-green-700' : 'bg-gray-100 text-gray-500']">
            {{ role.status === 1 ? '启用' : '禁用' }}
          </span>
        </div>
        <p class="mt-2 text-sm text-gray-500">{{ role.remark || '暂无描述' }}</p>
        <p class="mt-1 text-xs text-gray-400">创建于 {{ role.created_at }}</p>

        <div class="mt-4 flex gap-2 border-t pt-4">
          <button class="flex-1 rounded-lg px-3 py-1.5 text-xs font-medium text-primary hover:bg-primary/10 transition-colors">编辑</button>
          <button class="flex-1 rounded-lg px-3 py-1.5 text-xs font-medium text-blue-600 hover:bg-blue-50 transition-colors">权限</button>
          <button class="rounded-lg px-3 py-1.5 text-xs font-medium text-danger hover:bg-red-50 transition-colors" @click="deleteRole(role.id)">删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Plus } from 'lucide-vue-next'

const showAddModal = ref(false)
const roleList = ref([
  { id: 1, role_name: '超级管理员', role_key: 'admin', status: 1, remark: '拥有系统所有权限', created_at: '2026-01-01' },
  { id: 2, role_name: '安全管理员', role_key: 'security', status: 1, remark: '负责告警处理与安全配置', created_at: '2026-01-02' },
  { id: 3, role_name: '操作员', role_key: 'operator', status: 1, remark: '日常监控操作人员', created_at: '2026-01-03' },
  { id: 4, role_name: '观察员', role_key: 'viewer', status: 0, remark: '只读查看权限', created_at: '2026-01-04' },
])

function deleteRole(id: number) {
  if (confirm('确定删除该角色？')) roleList.value = roleList.value.filter(r => r.id !== id)
}
</script>
