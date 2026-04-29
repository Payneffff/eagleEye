<template>
  <div class="flex min-h-screen items-center justify-center bg-gradient-to-br from-gray-900 via-primary-dark/20 to-secondary/20">
    <div class="w-full max-w-md">
      <div class="mb-8 text-center">
        <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-gradient-to-br from-primary to-secondary shadow-lg shadow-primary/30">
          <Eye class="h-8 w-8 text-white" />
        </div>
        <h1 class="text-3xl font-bold text-white">EagleEye</h1>
        <p class="mt-2 text-sm text-white/60">安防监控智能识别系统</p>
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

          <div class="flex items-center justify-between text-sm">
            <label class="flex items-center gap-2 text-white/60 cursor-pointer">
              <input type="checkbox" class="rounded" />
              记住我
            </label>
            <a href="#" class="text-primary hover:text-primary-light transition-colors">忘记密码?</a>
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

        <div class="mt-6 text-center text-xs text-white/40">
          默认账号: admin / admin123
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Eye, Loader2 } from 'lucide-vue-next'

const router = useRouter()
const authStore = useAuthStore()

const loading = ref(false)
const form = reactive({
  username: '',
  password: '',
})

async function handleLogin() {
  if (!form.username || !form.password) return

  loading.value = true
  try {
    await authStore.login(form.username, form.password)
    router.push('/')
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}
</script>
