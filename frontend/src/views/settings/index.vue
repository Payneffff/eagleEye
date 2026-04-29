<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-bold text-gray-900">系统设置</h1>

    <div class="grid gap-5 lg:grid-cols-2">
      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">基本配置</h2>
        <div class="space-y-4">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-gray-700">系统名称</label>
            <input type="text" value="EagleEye 安防监控系统" class="w-full rounded-lg border border-gray-200 px-3 py-2.5 text-sm outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-gray-700">AI引擎地址</label>
            <input type="text" value="http://localhost:8004" class="w-full rounded-lg border border-gray-200 px-3 py-2.5 text-sm outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-gray-700">默认检测置信度</label>
            <input type="range" min="0" max="100" value="70" class="w-full accent-primary" />
            <p class="mt-1 text-xs text-gray-400">当前值: 0.70</p>
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">告警配置</h2>
        <div class="space-y-4">
          <div class="flex items-center justify-between rounded-lg bg-gray-50 px-4 py-3">
            <span class="text-sm text-gray-700">站内通知</span>
            <button class="relative h-6 w-11 rounded-full bg-primary transition-colors">
              <span class="absolute right-0.5 top-0.5 h-5 w-5 rounded-full bg-white shadow-sm"></span>
            </button>
          </div>
          <div class="flex items-center justify-between rounded-lg bg-gray-50 px-4 py-3">
            <span class="text-sm text-gray-700">WebSocket推送</span>
            <button class="relative h-6 w-11 rounded-full bg-primary transition-colors">
              <span class="absolute right-0.5 top-0.5 h-5 w-5 rounded-full bg-white shadow-sm"></span>
            </button>
          </div>
          <div class="flex items-center justify-between rounded-lg bg-gray-50 px-4 py-3">
            <span class="text-sm text-gray-700">Webhook通知</span>
            <button class="relative h-6 w-11 rounded-full bg-gray-300 transition-colors">
              <span class="absolute left-0.5 top-0.5 h-5 w-5 rounded-full bg-white shadow-sm"></span>
            </button>
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">存储配置</h2>
        <div class="space-y-4">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-gray-700">截图保存路径</label>
            <input type="text" value="/data/eagleeye/snapshots/" class="w-full rounded-lg border border-gray-200 px-3 py-2.5 text-sm outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-gray-700">录像保存天数</label>
            <input type="number" value="30" class="w-full rounded-lg border border-gray-200 px-3 py-2.5 text-sm outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-gray-700">存储清理策略</label>
            <select class="w-full rounded-lg border border-gray-200 px-3 py-2.5 text-sm outline-none focus:border-primary">
              <option>自动清理过期数据</option>
              <option>仅警告不自动删除</option>
              <option>手动管理</option>
            </select>
          </div>
        </div>
      </div>

      <div class="rounded-xl border bg-white p-5 shadow-sm">
        <h2 class="mb-4 text-base font-semibold text-gray-900">系统信息</h2>
        <div class="space-y-3 text-sm">
          <div class="flex justify-between"><span class="text-gray-500">版本</span><span class="font-medium text-gray-900">v1.0.0</span></div>
          <div class="flex justify-between"><span class="text-gray-500">Go版本</span><span class="font-mono text-gray-700">go1.24.2</span></div>
          <div class="flex justify-between"><span class="text-gray-500">Vue版本</span><span class="font-mono text-gray-700">3.5.32</span></div>
          <div class="flex justify-between"><span class="text-gray-500">启动时间</span><span class="font-mono text-gray-700">{{ new Date().toLocaleString() }}</span></div>
        </div>
      </div>
    </div>

    <div class="flex justify-end gap-3">
      <button class="rounded-lg border px-5 py-2.5 text-sm font-medium text-gray-600 hover:bg-gray-50 transition-colors">重置</button>
      <button class="rounded-lg bg-gradient-to-r from-primary to-secondary px-5 py-2.5 text-sm font-medium text-white shadow-sm hover:shadow-md transition-all">保存配置</button>
    </div>
  </div>
</template>
