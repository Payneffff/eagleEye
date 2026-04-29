import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/login/index.vue'),
      meta: { public: true }
    },
    {
      path: '/',
      name: 'Layout',
      component: () => import('@/components/layout/index.vue'),
      redirect: '/dashboard',
      children: [
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('@/views/dashboard/index.vue'),
          meta: { title: '首页', icon: 'LayoutDashboard' }
        },
        {
          path: 'devices',
          name: 'Devices',
          component: () => import('@/views/devices/index.vue'),
          meta: { title: '设备管理', icon: 'Video' }
        },
        {
          path: 'channels',
          name: 'Channels',
          component: () => import('@/views/channels/index.vue'),
          meta: { title: '通道管理', icon: 'Monitor' }
        },
        {
          path: 'alerts',
          name: 'Alerts',
          component: () => import('@/views/alerts/index.vue'),
          meta: { title: '告警中心', icon: 'Bell' }
        },
        {
          path: 'alert-rules',
          name: 'AlertRules',
          component: () => import('@/views/alert-rules/index.vue'),
          meta: { title: '告警规则', icon: 'Shield' }
        },
        {
          path: 'users',
          name: 'Users',
          component: () => import('@/views/users/index.vue'),
          meta: { title: '用户管理', icon: 'Users' }
        },
        {
          path: 'roles',
          name: 'Roles',
          component: () => import('@/views/roles/index.vue'),
          meta: { title: '角色管理', icon: 'ShieldCheck' }
        },
        {
          path: 'settings',
          name: 'Settings',
          component: () => import('@/views/settings/index.vue'),
          meta: { title: '系统设置', icon: 'Settings' }
        }
      ]
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'NotFound',
      component: () => import('@/views/error/404.vue')
    }
  ]
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  if (!to.meta.public && !authStore.isLoggedIn) {
    next('/login')
  } else if (to.path === '/login' && authStore.isLoggedIn) {
    next('/')
  } else {
    next()
  }
})

export default router
