<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">部门管理</h1>
      <button class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark transition-colors" @click="openAddModal(null)">+ 添加部门</button>
    </div>

    <div class="rounded-xl border bg-white p-6 shadow-sm">
      <div class="space-y-1">
        <template v-for="dept in departments" :key="dept.id">
          <DeptTreeNode :dept="dept" :level="0" @edit="openAddModal" @delete="confirmDelete" />
        </template>
        <div v-if="!departments.length" class="py-8 text-center text-gray-400">暂无部门数据</div>
      </div>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl">
        <h3 class="mb-4 text-lg font-semibold text-gray-900">{{ editingDept ? '编辑部门' : '添加部门' }}</h3>
        <form @submit.prevent="saveDept" class="space-y-4">
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">部门名称 <span class="text-red-500">*</span></label>
            <input v-model="deptForm.dept_name" type="text" required class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">负责人</label>
              <input v-model="deptForm.leader" type="text" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-sm font-medium text-gray-700">联系电话</label>
              <input v-model="deptForm.phone" type="text" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">邮箱</label>
            <input v-model="deptForm.email" type="email" class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary" />
          </div>
          <div class="flex justify-end gap-3 pt-2">
            <button type="button" class="rounded-lg border px-4 py-2 text-sm text-gray-700 hover:bg-gray-50" @click="showModal = false">取消</button>
            <button type="submit" class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark">保存</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getDeptTree, createDept, updateDept, deleteDept } from '@/api/dept'
import DeptTreeNode from '@/components/DeptTreeNode.vue'

interface DeptItem {
  id: number
  parent_id: number
  dept_name: string
  sort: number
  leader: string
  phone: string
  email: string
  status: number
  children?: DeptItem[]
}

const departments = ref<DeptItem[]>([])
const showModal = ref(false)
const editingDept = ref<DeptItem | null>(null)
const deptForm = ref({ dept_name: '', leader: '', phone: '', email: '', parent_id: 0, sort: 0, status: 1 })

async function loadDepts() {
  try {
    const data = await getDeptTree() as any
    departments.value = Array.isArray(data) ? data : (data?.list || [])
  } catch {}
}

function openAddModal(parent: DeptItem | null) {
  editingDept.value = null
  deptForm.value = { dept_name: '', leader: '', phone: '', email: '', parent_id: parent?.id || 0, sort: 0, status: 1 }
  showModal.value = true
}

async function saveDept() {
  try {
    if (editingDept.value) {
      await updateDept(editingDept.value.id, deptForm.value)
    } else {
      await createDept(deptForm.value)
    }
    showModal.value = false
    loadDepts()
  } catch {}
}

async function confirmDelete(dept: DeptItem) {
  if (!confirm(`确定删除部门「${dept.dept_name}」？`)) return
  try { await deleteDept(dept.id); loadDepts() } catch {}
}

onMounted(loadDepts)
</script>
