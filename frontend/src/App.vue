<template>
  <router-view />
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useAuthStore } from './stores/auth'

const authStore = useAuthStore()

onMounted(() => {
  // 初始化时检查登录状态
  authStore.checkAuth()
})
</script>

<style>
#app {
  width: 100%;
  height: 100%;
}
</style>
