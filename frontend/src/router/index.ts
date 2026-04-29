import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/login/index.vue'),
      meta: { public: true, title: '登录' }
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
          meta: { title: '工作台', icon: 'LayoutDashboard' }
        },
        {
          path: 'monitor',
          name: 'Monitor',
          component: () => import('@/views/monitor/index.vue'),
          meta: { title: '实时监控', icon: 'Eye' }
        },
        {
          path: 'playback',
          name: 'Playback',
          component: () => import('@/views/playback/index.vue'),
          meta: { title: '录像回放', icon: 'Film' }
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
          path: 'ai-config',
          name: 'AIConfig',
          component: () => import('@/views/ai-config/index.vue'),
          meta: { title: 'AI配置', icon: 'Brain' }
        },
        {
          path: 'detection-records',
          name: 'DetectionRecords',
          component: () => import('@/views/detection-records/index.vue'),
          meta: { title: '识别记录', icon: 'ScanSearch' }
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
          path: 'alert-history',
          name: 'AlertHistory',
          component: () => import('@/views/alert-history/index.vue'),
          meta: { title: '历史告警', icon: 'History' }
        },
        {
          path: 'alert-statistics',
          name: 'AlertStatistics',
          component: () => import('@/views/alert-statistics/index.vue'),
          meta: { title: '告警统计', icon: 'BarChart3' }
        },
        {
          path: 'statistics',
          name: 'Statistics',
          component: () => import('@/views/statistics/index.vue'),
          meta: { title: '数据统计', icon: 'TrendingUp' }
        },
        {
          path: 'users',
          name: 'Users',
          component: () => import('@/views/users/index.vue'),
          meta: { title: '用户管理', icon: 'Users', permission: 'system:user:list' }
        },
        {
          path: 'roles',
          name: 'Roles',
          component: () => import('@/views/roles/index.vue'),
          meta: { title: '角色管理', icon: 'ShieldCheck', permission: 'system:role:list' }
        },
        {
          path: 'depts',
          name: 'Depts',
          component: () => import('@/views/depts/index.vue'),
          meta: { title: '部门管理', icon: 'Building2', permission: 'system:dept:list' }
        },
        {
          path: 'operation-log',
          name: 'OperationLog',
          component: () => import('@/views/operation-log/index.vue'),
          meta: { title: '操作日志', icon: 'ScrollText', permission: 'system:log:list' }
        },
        {
          path: 'settings',
          name: 'Settings',
          component: () => import('@/views/settings/index.vue'),
          meta: { title: '系统设置', icon: 'Settings', permission: 'system:config:list' }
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

router.beforeEach((to, _from, next) => {
  const authStore = useAuthStore()

  document.title = to.meta.title
    ? `${to.meta.title} - EagleEye`
    : 'EagleEye'

  if (to.meta.public) {
    if (to.path === '/login' && authStore.isLoggedIn) {
      next('/')
    } else {
      next()
    }
    return
  }

  if (!authStore.isLoggedIn) {
    next('/login')
    return
  }

  if (to.meta.permission && !authStore.hasPermission(to.meta.permission as string)) {
    next('/dashboard')
    return
  }

  next()
})

export default router
