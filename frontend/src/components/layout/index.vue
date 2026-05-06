<template>
  <div class="flex h-screen w-screen bg-muted">
    <aside
      class="flex h-full flex-col border-r border-border bg-sidebar transition-all duration-200"
      :class="isCollapsed ? 'w-[52px]' : 'w-[220px]'"
    >
      <div class="flex h-14 items-center gap-2.5 border-b border-border px-4">
        <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-primary">
          <Eye class="h-4 w-4 text-white" />
        </div>
        <span v-if="!isCollapsed" class="text-sm font-semibold tracking-tight text-slate-800">{{ SYSTEM_NAME }}</span>
      </div>

      <nav class="flex-1 overflow-y-auto px-2 py-2">
        <template v-for="(group, gi) in menuGroups" :key="gi">
          <div v-if="!isCollapsed && group.label" class="mb-1 mt-4 px-3 text-[11px] font-medium uppercase tracking-wider text-slate-400 first:mt-0">{{ group.label }}</div>
          <router-link
            v-for="item in group.items"
            :key="item.path"
            :to="item.path"
            class="mb-0.5 flex items-center gap-2.5 rounded-md px-2.5 py-2 text-[13px] font-medium text-slate-500 transition-colors hover:bg-sidebar-hover hover:text-slate-700"
            :class="{ 'bg-sidebar-active text-primary': $route.path === item.path }"
          >
            <component :is="item.icon" class="h-[18px] w-[18px] shrink-0" />
            <span v-if="!isCollapsed">{{ item.title }}</span>
          </router-link>
        </template>
      </nav>
    </aside>

    <div class="flex flex-1 flex-col overflow-hidden">
      <header class="flex h-14 items-center justify-between border-b border-border bg-surface px-5">
        <div class="flex items-center gap-3">
          <button class="rounded-md p-1.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-600" @click="toggleSidebar">
            <Menu v-if="!isCollapsed" class="h-[18px] w-[18px]" />
            <PanelLeftClose v-else class="h-[18px] w-[18px]" />
          </button>
          <span class="text-[13px] text-slate-400">{{ currentRouteTitle }}</span>
        </div>

        <div class="flex items-center gap-3">
          <button
            class="relative rounded-md p-1.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-600"
            @click="$router.push('/alerts')"
          >
            <Bell class="h-[18px] w-[18px]" />
            <span v-if="alertStore.unreadCount > 0" class="absolute -right-0.5 -top-0.5 flex h-4 w-4 items-center justify-center rounded-full bg-danger text-[10px] font-bold text-white">
              {{ alertStore.unreadCount > 9 ? '9+' : alertStore.unreadCount }}
            </span>
          </button>

          <div class="h-5 w-px bg-border"></div>

          <div class="flex items-center gap-2">
            <div class="flex h-7 w-7 items-center justify-center rounded-md bg-primary text-[11px] font-bold text-white">
              {{ (authStore.user?.nickname || authStore.user?.username || '?').charAt(0).toUpperCase() }}
            </div>
            <span class="text-[13px] font-medium text-slate-700">{{ authStore.user?.nickname || authStore.user?.username }}</span>
          </div>
          <button
            class="flex items-center gap-1 rounded-md px-2.5 py-1.5 text-[13px] text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-700"
            @click="handleLogout"
          >
            <LogOut class="h-3.5 w-3.5" />
          </button>
        </div>
      </header>

      <main class="flex-1 overflow-y-auto p-5">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useAlertStore } from '@/stores/alert'
import { SYSTEM_NAME } from '@/lib/constants'
import {
  LayoutDashboard, Eye, Video, Monitor, Bell,
  ShieldCheck, Shield, Users, Settings,
  Menu, PanelLeftClose, LogOut, Brain, Film,
  ScanSearch, History, BarChart3, TrendingUp,
  Building2, ScrollText
} from 'lucide-vue-next'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const alertStore = useAlertStore()
const isCollapsed = ref(false)

const currentRouteTitle = computed(() => (route.meta.title as string) || '')

const allMenuGroups = [
  {
    label: '',
    items: [
      { path: '/dashboard', title: '工作台', icon: LayoutDashboard },
    ]
  },
  {
    label: '监控',
    items: [
      { path: '/monitor', title: '实时监控', icon: Eye },
      { path: '/playback', title: '录像回放', icon: Film },
    ]
  },
  {
    label: '设备',
    items: [
      { path: '/devices', title: '设备管理', icon: Video },
      { path: '/channels', title: '通道管理', icon: Monitor },
    ]
  },
  {
    label: 'AI',
    items: [
      { path: '/ai-config', title: 'AI配置', icon: Brain },
      { path: '/detection-records', title: '识别记录', icon: ScanSearch },
    ]
  },
  {
    label: '告警',
    items: [
      { path: '/alerts', title: '告警中心', icon: Bell },
      { path: '/alert-rules', title: '告警规则', icon: Shield },
      { path: '/alert-history', title: '历史告警', icon: History },
      { path: '/alert-statistics', title: '告警统计', icon: BarChart3 },
    ]
  },
  {
    label: '统计',
    items: [
      { path: '/statistics', title: '数据统计', icon: TrendingUp },
    ]
  },
  {
    label: '系统',
    items: [
      { path: '/users', title: '用户管理', icon: Users, permission: 'system:user:list' },
      { path: '/roles', title: '角色管理', icon: ShieldCheck, permission: 'system:role:list' },
      { path: '/depts', title: '部门管理', icon: Building2, permission: 'system:dept:list' },
      { path: '/operation-log', title: '操作日志', icon: ScrollText, permission: 'system:log:list' },
      { path: '/settings', title: '系统设置', icon: Settings, permission: 'system:config:list' },
    ]
  },
]

// 根据权限过滤菜单
const menuGroups = computed(() => {
  return allMenuGroups.map(group => ({
    ...group,
    items: group.items.filter(item => {
      // 如果没有权限要求，或者用户有该权限，则显示
      if (!item.permission) return true
      return authStore.hasPermission(item.permission)
    })
  })).filter(group => group.items.length > 0) // 过滤掉没有子项的分组
})

function toggleSidebar() {
  isCollapsed.value = !isCollapsed.value
}

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>
