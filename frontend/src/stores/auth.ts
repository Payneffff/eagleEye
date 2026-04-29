import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { login, getCurrentUser } from '@/api/auth'
import type { LoginForm, UserInfo } from '@/types'

export const useAuthStore = defineStore('auth', () => {
  // State
  const token = ref<string>(localStorage.getItem('token') || '')
  const user = ref<UserInfo | null>(null)
  const loading = ref(false)

  // Getters
  const isLoggedIn = computed(() => !!token.value)

  // Actions
  async function loginAction(form: LoginForm) {
    loading.value = true
    try {
      const res = await login(form)
      token.value = res.access_token
      user.value = res.user
      localStorage.setItem('token', res.access_token)
      return true
    } finally {
      loading.value = false
    }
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
    user.value = null
    localStorage.removeItem('token')
  }

  return {
    token,
    user,
    loading,
    isLoggedIn,
    loginAction,
    checkAuth,
    logout
  }
})
