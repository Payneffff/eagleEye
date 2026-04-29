<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">角色管理</h1>
      <button class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark transition-colors" @click="openAddModal">+ 添加角色</button>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="px-6 py-4">角色名称</th>
            <th class="px-6 py-4">角色编码</th>
            <th class="px-6 py-4">状态</th>
            <th class="px-6 py-4">备注</th>
            <th class="px-6 py-4">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="role in roleList" :key="role.id" class="hover:bg-gray-50 transition-colors">
            <td class="px-6 py-4 font-medium text-gray-900">{{ role.role_name }}</td>
            <td class="px-6 py-4 text-sm text-gray-600">{{ role.role_code }}</td>
            <td class="px-6 py-4">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', role.status === 1 ? 'bg-green-50 text-green-700' : 'bg-gray-100 text-gray-500']">
                {{ role.status === 1 ? '正常' : '禁用' }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ role.remark || '-' }}</td>
            <td class="px-6 py-4">
              <div class="flex items-center gap-2">
                <button class="text-sm text-primary hover:text-primary-dark" @click="editRole(role)">编辑</button>
                <button class="text-sm text-purple-600 hover:text-purple-700" @click="configPermission(role)">权限</button>
                <button class="text-sm text-red-500 hover:text-red-700" @click="confirmDelete(role)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!roleList.length">
            <td colspan="5" class="px-6 py-12 text-center text-gray-400">暂无角色数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl">
        <h3 class="mb-4 text-lg font-semibold text-gray-900">{{ editingRole ? '编辑角色' : '添加角色' }}</h3>
        <form @submit.prevent="saveRole" class="space-y-4">
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">角色名称 <span class="text-red-500">*</span></label>
            <input v-model="roleForm.role_name" type="text" required class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
          </div>
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">角色编码 <span class="text-red-500">*</span></label>
            <input v-model="roleForm.role_code" type="text" required class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
          </div>
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">备注</label>
            <textarea v-model="roleForm.remark" rows="3" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary"></textarea>
          </div>
          <div class="flex justify-end gap-3 pt-2">
            <button type="button" class="rounded-lg border px-4 py-2 text-sm text-gray-700 hover:bg-gray-50" @click="showModal = false">取消</button>
            <button type="submit" class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark">保存</button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="showPermModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showPermModal = false">
      <div class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl">
        <h3 class="mb-4 text-lg font-semibold text-gray-900">权限配置 - {{ permRole?.role_name }}</h3>
        <div class="max-h-96 overflow-y-auto">
          <div v-for="perm in permissionTree" :key="perm.id" class="mb-3">
            <label class="flex items-center gap-2 font-medium text-gray-900">
              <input type="checkbox" :value="perm.id" v-model="selectedPermIds" class="rounded" /> {{ perm.name }}
            </label>
            <div v-if="perm.children" class="ml-6 mt-1 space-y-1">
              <label v-for="child in perm.children" :key="child.id" class="flex items-center gap-2 text-sm text-gray-700">
                <input type="checkbox" :value="child.id" v-model="selectedPermIds" class="rounded" /> {{ child.name }}
              </label>
            </div>
          </div>
        </div>
        <div class="mt-4 flex justify-end gap-3">
          <button class="rounded-lg border px-4 py-2 text-sm text-gray-700 hover:bg-gray-50" @click="showPermModal = false">取消</button>
          <button class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark" @click="savePermissions">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getRoleList, createRole, updateRole, deleteRole, getPermissionTree, assignRolePermissions } from '@/api/role'
import type { Role, CreateRoleRequest, Permission } from '@/types'

const roleList = ref<Role[]>([])
const showModal = ref(false)
const showPermModal = ref(false)
const editingRole = ref<Role | null>(null)
const permRole = ref<Role | null>(null)
const roleForm = ref<CreateRoleRequest>({ role_name: '', role_code: '', status: 1, remark: '' })
const permissionTree = ref<Permission[]>([])
const selectedPermIds = ref<number[]>([])

async function loadRoles() {
  try {
    const data = await getRoleList() as any
    roleList.value = data?.list || []
  } catch {}
}

function openAddModal() {
  editingRole.value = null
  roleForm.value = { role_name: '', role_code: '', status: 1, remark: '' }
  showModal.value = true
}

function editRole(role: Role) {
  editingRole.value = role
  roleForm.value = { role_name: role.role_name, role_code: role.role_code, status: role.status, remark: role.remark }
  showModal.value = true
}

async function saveRole() {
  try {
    if (editingRole.value) { await updateRole(editingRole.value.id, roleForm.value) }
    else { await createRole(roleForm.value) }
    showModal.value = false
    loadRoles()
  } catch {}
}

async function configPermission(role: Role) {
  permRole.value = role
  selectedPermIds.value = role.menu_ids || []
  try {
    permissionTree.value = await getPermissionTree() as any
  } catch {}
  showPermModal.value = true
}

async function savePermissions() {
  if (!permRole.value) return
  try {
    await assignRolePermissions(permRole.value.id, selectedPermIds.value)
    showPermModal.value = false
    loadRoles()
  } catch {}
}

async function confirmDelete(role: Role) {
  if (!confirm(`确定删除角色「${role.role_name}」？`)) return
  try { await deleteRole(role.id); loadRoles() } catch {}
}

onMounted(loadRoles)
