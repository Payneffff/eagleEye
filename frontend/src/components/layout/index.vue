<template>
  <div class="flex h-screen w-screen">
    <aside
      class="h-full bg-sidebar text-white transition-all duration-300 flex flex-col"
      :class="isCollapsed ? 'w-16' : 'w-56'"
    >
      <div class="flex h-16 items-center justify-center gap-3 border-b border-white/10">
        <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-gradient-to-br from-primary to-secondary">
          <Eye class="h-5 w-5" />
        </div>
        <span v-if="!isCollapsed" class="text-lg font-semibold tracking-wide">{{ SYSTEM_NAME }}</span>
      </div>

      <nav class="flex-1 overflow-y-auto px-3 py-4">
        <router-link
          v-for="item in menuItems"
          :key="item.path"
          :to="item.path"
          class="mb-1 flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-white/70 transition-all duration-200 hover:bg-sidebar-hover hover:text-white"
          :class="{ 'bg-primary/20 text-white': $route.path === item.path }"
        >
          <component :is="item.icon" class="h-5 w-5 shrink-0" />
          <span v-if="!isCollapsed">{{ item.title }}</span>
        </router-link>
      </nav>
    </aside>

    <div class="flex flex-1 flex-col overflow-hidden bg-gray-50">
      <header class="flex h-16 items-center justify-between border-b bg-white px-6 shadow-sm">
        <div class="flex items-center gap-3">
          <button
            class="rounded-md p-2 text-gray-500 transition-colors hover:bg-gray-100"
            @click="toggleSidebar"
          >
            <Menu v-if="!isCollapsed" class="h-5 w-5" />
            <PanelLeftClose v-else class="h-5 w-5" />
          </button>
          <span class="text-sm text-gray-400">{{ currentRouteTitle }}</span>
        </div>

        <div class="flex items-center gap-4">
          <button
            class="relative rounded-md p-2 text-gray-500 transition-colors hover:bg-gray-100"
            @click="$router.push('/alerts')"
          >
            <Bell class="h-5 w-5" />
            <span v-if="alertStore.unreadCount > 0" class="absolute -right-0.5 -top-0.5 flex h-4 w-4 items-center justify-center rounded-full bg-danger text-[10px] font-bold text-white">
              {{ alertStore.unreadCount > 9 ? '9+' : alertStore.unreadCount }}
            </span>
          </button>

          <div class="flex items-center gap-2 text-sm text-gray-600">
            <div class="flex h-8 w-8 items-center justify-center rounded-full bg-gradient-to-br from-primary to-secondary p-0.5">
              <div class="flex h-full w-full items-center justify-center rounded-full bg-white text-xs font-bold text-primary">
                {{ (authStore.user?.nickname || authStore.user?.username || '?').charAt(0).toUpperCase() }}
              </div>
            </div>
            <span class="font-medium">{{ authStore.user?.nickname || authStore.user?.username }}</span>
          </div>
          <button
            class="flex items-center gap-1.5 rounded-md bg-gray-100 px-3 py-1.5 text-sm text-gray-600 transition-colors hover:bg-gray-200"
            @click="handleLogout"
          >
            <LogOut class="h-4 w-4" />
            退出
          </button>
        </div>
      </header>

      <main class="flex-1 overflow-y-auto p-6">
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

const menuItems = [
  { path: '/dashboard', title: '工作台', icon: LayoutDashboard },
  { path: '/monitor', title: '实时监控', icon: Eye },
  { path: '/playback', title: '录像回放', icon: Film },
  { path: '/devices', title: '设备管理', icon: Video },
  { path: '/channels', title: '通道管理', icon: Monitor },
  { path: '/ai-config', title: 'AI配置', icon: Brain },
  { path: '/detection-records', title: '识别记录', icon: ScanSearch },
  { path: '/alerts', title: '告警中心', icon: Bell },
  { path: '/alert-rules', title: '告警规则', icon: Shield },
  { path: '/alert-history', title: '历史告警', icon: History },
  { path: '/alert-statistics', title: '告警统计', icon: BarChart3 },
  { path: '/statistics', title: '数据统计', icon: TrendingUp },
  { path: '/users', title: '用户管理', icon: Users },
  { path: '/roles', title: '角色管理', icon: ShieldCheck },
  { path: '/depts', title: '部门管理', icon: Building2 },
  { path: '/operation-log', title: '操作日志', icon: ScrollText },
  { path: '/settings', title: '系统设置', icon: Settings },
]

function toggleSidebar() {
  isCollapsed.value = !isCollapsed.value
}

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>
