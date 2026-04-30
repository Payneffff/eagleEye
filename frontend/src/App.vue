<template>
  <router-view />
  <Toaster rich-colors position="top-right" />
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useAuthStore } from './stores/auth'
import { Toaster } from 'vue-sonner'

const authStore = useAuthStore()

onMounted(() => {
  authStore.checkAuth()
})
</script>
