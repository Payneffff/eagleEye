<template>
  <div class="layout">
    <!-- 侧边栏 -->
    <aside class="sidebar" :class="{ collapsed: isCollapsed }">
      <div class="logo">
        <img src="/vite.svg" alt="logo" />
        <span v-if="!isCollapsed">EagleEye</span>
      </div>
      
      <nav class="menu">
        <router-link
          v-for="item in menuItems"
          :key="item.path"
          :to="item.path"
          class="menu-item"
          :class="{ active: $route.path === item.path }"
        >
          <component :is="item.icon" class="menu-icon" />
          <span v-if="!isCollapsed">{{ item.title }}</span>
        </router-link>
      </nav>
    </aside>

    <!-- 主内容区 -->
    <div class="main">
      <!-- 顶部导航 -->
      <header class="header">
        <button class="collapse-btn" @click="toggleSidebar">
          <Menu v-if="!isCollapsed" />
          <MenuOpen v-else />
        </button>
        
        <div class="header-right">
          <div class="user-info">
            <span>{{ authStore.user?.nickname || authStore.user?.username }}</span>
            <button class="logout-btn" @click="handleLogout">
              <LogOut />
              退出
            </button>
          </div>
        </div>
      </header>

      <!-- 内容区 -->
      <main class="content">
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
  LogOut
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

<style scoped>
.layout {
  display: flex;
  width: 100%;
  height: 100%;
}

.sidebar {
  width: 220px;
  height: 100%;
  background: #1a1a2e;
  color: #fff;
  transition: width 0.3s;
  display: flex;
  flex-direction: column;
}

.sidebar.collapsed {
  width: 64px;
}

.logo {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.logo img {
  width: 32px;
  height: 32px;
}

.logo span {
  font-size: 18px;
  font-weight: 600;
}

.menu {
  flex: 1;
  padding: 16px 0;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 24px;
  color: rgba(255, 255, 255, 0.7);
  text-decoration: none;
  transition: all 0.3s;
}

.menu-item:hover,
.menu-item.active {
  color: #fff;
  background: rgba(255, 255, 255, 0.1);
}

.menu-icon {
  width: 20px;
  height: 20px;
}

.main {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: #f5f7fa;
}

.header {
  height: 64px;
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
}

.collapse-btn {
  background: none;
  border: none;
  cursor: pointer;
  color: #666;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 24px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 16px;
}

.logout-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: #f5f5f5;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  color: #666;
  transition: all 0.3s;
}

.logout-btn:hover {
  background: #e0e0e0;
}

.content {
  flex: 1;
  padding: 24px;
  overflow-y: auto;
}
</style>
