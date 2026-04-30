<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">用户管理</h1>
      <div class="flex items-center gap-2">
        <input v-model="keyword" type="text" placeholder="搜索用户名/姓名" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary focus:ring-1 focus:ring-primary/20" @keyup.enter="searchUsers" />
        <button class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark" @click="openAddModal">+ 添加用户</button>
      </div>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="px-4 py-3">用户名</th>
            <th class="px-4 py-3">姓名</th>
            <th class="px-4 py-3">邮箱</th>
            <th class="px-4 py-3">手机号</th>
            <th class="px-4 py-3">状态</th>
            <th class="px-4 py-3">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="user in userList" :key="user.id" class="hover:bg-slate-50/50">
            <td class="px-4 py-3 text-sm font-medium text-slate-900">{{ user.username }}</td>
            <td class="px-4 py-3 text-sm text-slate-600">{{ user.nickname }}</td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ user.email || '-' }}</td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ user.phone || '-' }}</td>
            <td class="px-4 py-3">
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', user.status === 1 ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700']">
                {{ user.status === 1 ? '正常' : '禁用' }}
              </span>
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-3">
                <button class="text-xs text-primary hover:text-primary-dark" @click="editUser(user)">编辑</button>
                <button class="text-xs text-amber-600 hover:text-amber-700" @click="resetPassword(user)">重置密码</button>
                <button class="text-xs text-red-600 hover:text-red-700" @click="confirmDelete(user)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!userList.length">
            <td colspan="6" class="px-4 py-10 text-center text-sm text-slate-400">暂无用户数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="total > pageSize" class="flex items-center justify-between">
      <span class="text-xs text-slate-400">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page--">上一页</button>
        <span class="text-xs text-slate-500">{{ page }} / {{ totalPages }}</span>
        <button :disabled="page >= totalPages" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page++">下一页</button>
      </div>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40" @click.self="showModal = false">
      <div class="w-full max-w-lg rounded-lg border border-slate-200 bg-white p-5 shadow-xl">
        <h3 class="mb-4 text-sm font-semibold text-slate-900">{{ editingUser ? '编辑用户' : '添加用户' }}</h3>
        <form @submit.prevent="saveUser" class="space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">用户名 <span class="text-red-500">*</span></label>
              <input v-model="userForm.username" type="text" required :disabled="!!editingUser" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary disabled:bg-slate-50" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">姓名 <span class="text-red-500">*</span></label>
              <input v-model="userForm.nickname" type="text" required class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div v-if="!editingUser">
              <label class="mb-1 block text-xs font-medium text-slate-600">密码 <span class="text-red-500">*</span></label>
              <input v-model="userForm.password" type="password" :required="!editingUser" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">邮箱</label>
              <input v-model="userForm.email" type="email" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">手机号</label>
              <input v-model="userForm.phone" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">状态</label>
              <select v-model="userForm.status" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary">
                <option :value="1">正常</option>
                <option :value="0">禁用</option>
              </select>
            </div>
          </div>
          <div class="flex justify-end gap-2 pt-1">
            <button type="button" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm text-slate-600 hover:bg-slate-50" @click="showModal = false">取消</button>
            <button type="submit" class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark">保存</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { getUserList, createUser, updateUser, deleteUser as deleteUserApi, resetPassword as resetPasswordApi } from '@/api/user'
import { toast } from 'vue-sonner'
import type { User, CreateUserRequest } from '@/types'

const userList = ref<User[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const showModal = ref(false)
const editingUser = ref<User | null>(null)
const userForm = ref<CreateUserRequest & { password?: string }>({
  username: '', password: '', nickname: '', email: '', phone: '', status: 1
})

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

async function loadUsers() {
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (keyword.value) params.keyword = keyword.value
    const data = await getUserList(params) as any
    userList.value = data?.list || []
    total.value = data?.total || 0
  } catch {}
}

function searchUsers() { page.value = 1; loadUsers() }

function editUser(user: User) {
  editingUser.value = user
  userForm.value = { username: user.username, password: '', nickname: user.nickname, email: user.email, phone: user.phone, status: user.status }
  showModal.value = true
}

function openAddModal() {
  editingUser.value = null
  userForm.value = { username: '', password: '', nickname: '', email: '', phone: '', status: 1 }
  showModal.value = true
}

async function saveUser() {
  try {
    if (editingUser.value) {
      const { password, ...updateData } = userForm.value
      await updateUser(editingUser.value.id, updateData)
    } else {
      await createUser(userForm.value)
    }
    toast.success(editingUser.value ? '用户更新成功' : '用户添加成功')
    showModal.value = false
    editingUser.value = null
    loadUsers()
  } catch {}
}

async function resetPassword(user: User) {
  if (!confirm(`确定重置用户「${user.nickname}」的密码？`)) return
  try { await resetPasswordApi(user.id); toast.success('密码重置成功') } catch {}
}

async function confirmDelete(user: User) {
  if (!confirm(`确定删除用户「${user.nickname}」？`)) return
  try { await deleteUserApi(user.id); toast.success('用户删除成功'); loadUsers() } catch {}
}

watch(page, loadUsers)
onMounted(loadUsers)
</script>
