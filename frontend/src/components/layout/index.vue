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
        <span v-if="!isCollapsed" class="text-lg font-semibold tracking-wide">EagleEye</span>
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
        <button
          class="rounded-md p-2 text-gray-500 transition-colors hover:bg-gray-100"
          @click="toggleSidebar"
        >
          <Menu v-if="!isCollapsed" class="h-5 w-5" />
          <MenuOpen v-else class="h-5 w-5" />
        </button>

        <div class="flex items-center gap-4">
          <div class="flex items-center gap-2 text-sm text-gray-600">
            <Avatar class="h-8 w-8 rounded-full bg-gradient-to-br from-primary to-secondary p-0.5">
              <div class="flex h-full w-full items-center justify-center rounded-full bg-white text-xs font-bold text-primary">
                {{ (authStore.user?.nickname || authStore.user?.username || '?').charAt(0).toUpperCase() }}
              </div>
            </Avatar>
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
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  LayoutDashboard,
  Video,
  Monitor,
  Bell,
  ShieldCheck,
  Shield,
  Users,
  Settings,
  Menu,
  MenuOpen,
  LogOut,
  Eye,
} from 'lucide-vue-next'

const router = useRouter()
const authStore = useAuthStore()
const isCollapsed = ref(false)

const menuItems = [
  { path: '/dashboard', title: '首页', icon: LayoutDashboard },
  { path: '/devices', title: '设备管理', icon: Video },
  { path: '/channels', title: '通道管理', icon: Monitor },
  { path: '/alerts', title: '告警中心', icon: Bell },
  { path: '/alert-rules', title: '告警规则', icon: Shield },
  { path: '/users', title: '用户管理', icon: Users },
  { path: '/roles', title: '角色管理', icon: ShieldCheck },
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
