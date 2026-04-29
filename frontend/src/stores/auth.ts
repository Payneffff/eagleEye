import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { login as loginApi, getCurrentUser, refreshToken as refreshTokenApi } from '@/api/auth'
import type { LoginRequest, LoginResponse, UserInfo } from '@/types'
import { STORAGE_KEYS } from '@/lib/constants'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem(STORAGE_KEYS.TOKEN) || '')
  const refreshTokenVal = ref<string>(localStorage.getItem(STORAGE_KEYS.REFRESH_TOKEN) || '')
  const user = ref<UserInfo | null>(null)
  const loading = ref(false)

  const isLoggedIn = computed(() => !!token.value)
  const permissions = computed(() => user.value?.permissions || [])
  const roles = computed(() => user.value?.roles || [])

  async function login(form: LoginRequest): Promise<boolean> {
    loading.value = true
    try {
      const res: LoginResponse = await loginApi(form)
      token.value = res.access_token
      refreshTokenVal.value = res.refresh_token
      user.value = res.user
      localStorage.setItem(STORAGE_KEYS.TOKEN, res.access_token)
      localStorage.setItem(STORAGE_KEYS.REFRESH_TOKEN, res.refresh_token)
      return true
    } catch {
      return false
    } finally {
      loading.value = false
    }
  }

  async function refreshAccessToken(): Promise<string> {
    const res: LoginResponse = await refreshTokenApi(refreshTokenVal.value)
    token.value = res.access_token
    refreshTokenVal.value = res.refresh_token
    localStorage.setItem(STORAGE_KEYS.TOKEN, res.access_token)
    localStorage.setItem(STORAGE_KEYS.REFRESH_TOKEN, res.refresh_token)
    return res.access_token
  }

  async function checkAuth() {
    if (!token.value) return false

    try {
      const res = await getCurrentUser()
      user.value = res
      return true
    } catch {
      logout()
      return false
    }
  }

  function logout() {
    token.value = ''
    refreshTokenVal.value = ''
    user.value = null
    localStorage.removeItem(STORAGE_KEYS.TOKEN)
    localStorage.removeItem(STORAGE_KEYS.REFRESH_TOKEN)
  }

  function hasPermission(permission: string): boolean {
    return permissions.value.includes(permission)
  }

  function hasRole(role: string): boolean {
    return roles.value.includes(role)
  }

  return {
    token,
    refreshToken: refreshTokenVal,
    user,
    loading,
    isLoggedIn,
    permissions,
    roles,
    login,
    refreshAccessToken,
    checkAuth,
    logout,
    hasPermission,
    hasRole
  }
})
