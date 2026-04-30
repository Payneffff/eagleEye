<template>
  <div class="flex min-h-screen items-center justify-center bg-slate-50">
    <div class="text-center">
      <h1 class="text-7xl font-bold text-slate-200">404</h1>
      <p class="mt-2 text-base font-medium text-slate-700">页面未找到</p>
      <p class="mt-1 text-sm text-slate-400">您访问的页面不存在或已被移除</p>
      <button
        class="mt-6 rounded-md bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark"
        @click="$router.push('/')"
      >返回首页</button>
    </div>
  </div>
</template>
