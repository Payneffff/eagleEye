<template>
  <div>
    <div
      :class="['flex items-center gap-2 rounded-md px-2.5 py-2 hover:bg-slate-50 cursor-pointer']"
      :style="{ paddingLeft: `${level * 20 + 10}px` }"
    >
      <button v-if="dept.children?.length" class="text-slate-400" @click.stop="expanded = !expanded">
        <svg :class="['w-3.5 h-3.5 transition-transform', expanded ? 'rotate-90' : '']" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" /></svg>
      </button>
      <span v-else class="w-3.5" />
      <span class="flex-1 text-sm text-slate-800">{{ dept.dept_name }}</span>
      <span v-if="dept.leader" class="text-xs text-slate-400">{{ dept.leader }}</span>
      <span :class="['rounded-full px-1.5 py-0.5 text-[11px] font-medium', dept.status === 1 ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700']">
        {{ dept.status === 1 ? '正常' : '禁用' }}
      </span>
      <div class="flex items-center gap-2">
        <button class="text-xs text-primary hover:text-primary-dark" @click.stop="$emit('edit', dept)">编辑</button>
        <button class="text-xs text-primary hover:text-primary-dark" @click.stop="$emit('edit', null)">添加子部门</button>
        <button class="text-xs text-red-600 hover:text-red-700" @click.stop="$emit('delete', dept)">删除</button>
      </div>
    </div>
    <div v-if="expanded && dept.children?.length">
      <DeptTreeNode
        v-for="child in dept.children"
        :key="child.id"
        :dept="child"
        :level="level + 1"
        @edit="$emit('edit', $event)"
        @delete="$emit('delete', $event)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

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

defineProps<{
  dept: DeptItem
  level: number
}>()

defineEmits<{
  edit: [dept: DeptItem | null]
  delete: [dept: DeptItem]
}>()

const expanded = ref(true)
</script>
