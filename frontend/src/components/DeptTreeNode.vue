<template>
  <div>
    <div
      :class="['flex items-center gap-2 rounded-lg px-3 py-2 hover:bg-gray-50 transition-colors cursor-pointer']"
      :style="{ paddingLeft: `${level * 24 + 12}px` }"
    >
      <button v-if="dept.children?.length" class="text-gray-400" @click.stop="expanded = !expanded">
        <svg :class="['w-4 h-4 transition-transform', expanded ? 'rotate-90' : '']" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" /></svg>
      </button>
      <span v-else class="w-4" />
      <span class="flex-1 text-sm font-medium text-gray-900">{{ dept.dept_name }}</span>
      <span v-if="dept.leader" class="text-xs text-gray-500">{{ dept.leader }}</span>
      <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', dept.status === 1 ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-600']">
        {{ dept.status === 1 ? '正常' : '禁用' }}
      </span>
      <div class="flex items-center gap-1">
        <button class="text-xs text-primary hover:text-primary-dark" @click.stop="$emit('edit', dept)">编辑</button>
        <button class="text-xs text-primary hover:text-primary-dark" @click.stop="$emit('edit', null)">添加子部门</button>
        <button class="text-xs text-red-500 hover:text-red-700" @click.stop="$emit('delete', dept)">删除</button>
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
