<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">部门管理</h1>
      <button class="rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary-dark" @click="openAddModal(null)">+ 添加部门</button>
    </div>

    <div class="rounded-lg border border-slate-200 bg-white p-4">
      <div class="space-y-0.5">
        <template v-for="dept in departments" :key="dept.id">
          <DeptTreeNode :dept="dept" :level="0" @edit="openAddModal" @delete="confirmDelete" />
        </template>
        <div v-if="!departments.length" class="py-8 text-center text-sm text-slate-400">暂无部门数据</div>
      </div>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40" @click.self="showModal = false">
      <div class="w-full max-w-lg rounded-lg border border-slate-200 bg-white p-5 shadow-xl">
        <h3 class="mb-4 text-sm font-semibold text-slate-900">{{ editingDept ? '编辑部门' : '添加部门' }}</h3>
        <form @submit.prevent="saveDept" class="space-y-3">
          <div>
            <label class="mb-1 block text-xs font-medium text-slate-600">部门名称 <span class="text-red-500">*</span></label>
            <input v-model="deptForm.dept_name" type="text" required class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">负责人</label>
              <input v-model="deptForm.leader" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-slate-600">联系电话</label>
              <input v-model="deptForm.phone" type="text" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
            </div>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-slate-600">邮箱</label>
            <input v-model="deptForm.email" type="email" class="w-full rounded-md border border-slate-200 px-3 py-2 text-sm outline-none focus:border-primary" />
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
import { ref, onMounted } from 'vue'
import { getDeptTree, createDept, updateDept, deleteDept } from '@/api/dept'
import { toast } from 'vue-sonner'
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
    toast.success(editingDept.value ? '部门更新成功' : '部门添加成功')
    showModal.value = false
    loadDepts()
  } catch {}
}

async function confirmDelete(dept: DeptItem) {
  if (!confirm(`确定删除部门「${dept.dept_name}」？`)) return
  try { await deleteDept(dept.id); toast.success('部门删除成功'); loadDepts() } catch {}
}

onMounted(loadDepts)
</script>
