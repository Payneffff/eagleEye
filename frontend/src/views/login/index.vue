<template>
  <div class="flex min-h-screen bg-slate-50">
    <div class="hidden lg:flex lg:w-[480px] xl:w-[560px] flex-col justify-between bg-slate-800 p-10">
      <div>
        <div class="flex items-center gap-2.5">
          <div class="flex h-8 w-8 items-center justify-center rounded-md bg-primary">
            <Eye class="h-4 w-4 text-white" />
          </div>
          <span class="text-sm font-semibold text-white">{{ SYSTEM_NAME }}</span>
        </div>
      </div>
      <div>
        <h2 class="text-2xl font-semibold text-white">{{ SYSTEM_SUBTITLE }}</h2>
        <p class="mt-3 text-sm leading-relaxed text-slate-400">
          基于 AI 视觉识别技术，提供人员入侵、安全帽检测、烟火识别等多场景智能监控能力，助力企业安全生产管理。
        </p>
      </div>
      <p class="text-xs text-slate-500">&copy; {{ new Date().getFullYear() }} EagleEye</p>
    </div>

    <div class="flex flex-1 items-center justify-center px-6">
      <div class="w-full max-w-sm">
        <div class="mb-8 lg:hidden">
          <div class="flex items-center gap-2.5">
            <div class="flex h-8 w-8 items-center justify-center rounded-md bg-primary">
              <Eye class="h-4 w-4 text-white" />
            </div>
            <span class="text-sm font-semibold text-slate-800">{{ SYSTEM_NAME }}</span>
          </div>
        </div>

        <h1 class="text-xl font-semibold text-slate-900">登录</h1>
        <p class="mt-1 text-sm text-slate-500">请输入账号密码登录系统</p>

        <form @submit.prevent="handleLogin" class="mt-6 space-y-4">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">用户名</label>
            <input
              v-model="form.username"
              type="text"
              placeholder="请输入用户名"
              class="w-full rounded-md border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-900 placeholder:text-slate-400 outline-none transition-colors focus:border-primary focus:ring-1 focus:ring-primary/20"
            />
          </div>

          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">密码</label>
            <input
              v-model="form.password"
              type="password"
              placeholder="请输入密码"
              class="w-full rounded-md border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-900 placeholder:text-slate-400 outline-none transition-colors focus:border-primary focus:ring-1 focus:ring-primary/20"
              @keyup.enter="handleLogin"
            />
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="flex w-full items-center justify-center gap-2 rounded-md bg-primary px-4 py-2.5 text-sm font-medium text-white transition-colors hover:bg-primary-dark disabled:opacity-60"
          >
            <Loader2 v-if="loading" class="h-4 w-4 animate-spin" />
            {{ loading ? '登录中...' : '登 录' }}
          </button>

          <div v-if="errorMsg" class="rounded-md bg-red-50 px-3 py-2 text-center text-sm text-red-700">
            {{ errorMsg }}
          </div>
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
</script>
