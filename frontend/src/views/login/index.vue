<template>
  <div class="flex min-h-screen items-center justify-center bg-gradient-to-br from-gray-900 via-primary-dark/20 to-secondary/20">
    <div class="w-full max-w-md">
      <div class="mb-8 text-center">
        <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-gradient-to-br from-primary to-secondary shadow-lg shadow-primary/30">
          <Eye class="h-8 w-8 text-white" />
        </div>
        <h1 class="text-3xl font-bold text-white">{{ SYSTEM_NAME }}</h1>
        <p class="mt-2 text-sm text-white/60">{{ SYSTEM_SUBTITLE }}</p>
      </div>

      <div class="rounded-2xl bg-white/10 p-8 backdrop-blur-xl border border-white/10 shadow-2xl">
        <form @submit.prevent="handleLogin" class="space-y-5">
          <div>
            <label class="mb-2 block text-sm font-medium text-white/80">用户名</label>
            <input
              v-model="form.username"
              type="text"
              placeholder="请输入用户名"
              class="w-full rounded-lg border border-white/20 bg-white/10 px-4 py-3 text-white placeholder:text-white/40 outline-none transition-all focus:border-primary focus:ring-2 focus:ring-primary/30"
            />
          </div>

          <div>
            <label class="mb-2 block text-sm font-medium text-white/80">密码</label>
            <input
              v-model="form.password"
              type="password"
              placeholder="请输入密码"
              class="w-full rounded-lg border border-white/20 bg-white/10 px-4 py-3 text-white placeholder:text-white/40 outline-none transition-all focus:border-primary focus:ring-2 focus:ring-primary/30"
              @keyup.enter="handleLogin"
            />
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="flex w-full items-center justify-center gap-2 rounded-lg bg-gradient-to-r from-primary to-secondary px-4 py-3 text-base font-semibold text-white shadow-lg shadow-primary/25 transition-all hover:shadow-xl hover:shadow-primary/40 disabled:opacity-50"
          >
            <Loader2 v-if="loading" class="h-5 w-5 animate-spin" />
            {{ loading ? '登录中...' : '登 录' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { SYSTEM_NAME, SYSTEM_SUBTITLE } from '@/lib/constants'
import { Eye, Loader2 } from 'lucide-vue-next'
import type { LoginRequest } from '@/types'

const router = useRouter()
const authStore = useAuthStore()

const loading = ref(false)
const errorMsg = ref('')
const form = reactive<LoginRequest>({
  username: '',
  password: '',
})

async function handleLogin() {
  if (!form.username || !form.password) {
    errorMsg.value = '请输入用户名和密码'
    return
  }

  loading.value = true
  errorMsg.value = ''
  try {
    const success = await authStore.login(form)
    if (success) {
      router.push('/')
    } else {
      errorMsg.value = '用户名或密码错误'
    }
  } catch {
    errorMsg.value = '登录失败，请稍后重试'
  } finally {
    loading.value = false
  }
}
