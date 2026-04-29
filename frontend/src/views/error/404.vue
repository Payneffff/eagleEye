<template>
  <div class="flex min-h-screen items-center justify-center bg-gray-50">
    <div class="text-center">
      <h1 class="text-8xl font-black text-primary/20">404</h1>
      <p class="mt-2 text-xl font-semibold text-gray-700">页面未找到</p>
      <p class="mt-1 text-sm text-gray-400">您访问的页面不存在或已被移除</p>
      <button
        class="mt-6 inline-flex items-center gap-2 rounded-lg bg-gradient-to-r from-primary to-secondary px-5 py-2.5 text-sm font-medium text-white shadow-sm hover:shadow-md transition-all"
        @click="$router.push('/')"
      >
        返回首页
      </button>
    </div>
  </div>
</template>
