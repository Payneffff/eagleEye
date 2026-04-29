<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-bold text-gray-900">通道管理</h1>
    <p class="text-sm text-gray-500">选择设备查看其下的视频通道，可配置AI识别参数</p>

    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
      <div
        v-for="ch in channelList"
        :key="ch.id"
        class="group rounded-xl border bg-white p-4 shadow-sm transition-all hover:shadow-md hover:border-primary/30"
      >
        <div class="flex items-start justify-between">
          <div class="flex items-center gap-3">
            <div
              :class="[
                'flex h-10 w-10 items-center justify-center rounded-lg',
                ch.online_status === 1 ? 'bg-green-50 text-green-600' : 'bg-gray-100 text-gray-400'
              ]"
            >
              <Video class="h-5 w-5" />
            </div>
            <div>
              <p class="font-medium text-gray-900">{{ ch.channel_name }}</p>
              <p class="text-xs text-gray-500">CH{{ String(ch.channel_no).padStart(2, '0') }} · {{ ch.device_name }}</p>
            </div>
          </div>
          <span
            :class="[
              'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium',
              ch.online_status === 1 ? 'bg-green-50 text-green-700' : 'bg-gray-100 text-gray-500'
            ]"
          >
            {{ ch.online_status === 1 ? '在线' : '离线' }}
          </span>
        </div>

        <div class="mt-3 flex flex-wrap gap-1.5">
          <span
            v-if="ch.ai_enabled === 1"
            class="inline-flex items-center gap-1 rounded-full bg-purple-50 px-2 py-0.5 text-xs font-medium text-purple-700"
          >
            <Brain class="h-3 w-3" /> AI
          </span>
          <span
            v-if="ch.ptz_enabled === 1"
            class="inline-flex items-center gap-1 rounded-full bg-blue-50 px-2 py-0.5 text-xs font-medium text-blue-700"
          >
            <Move class="h-3 w-3" /> PTZ
          </span>
        </div>

        <div class="mt-3 flex gap-2">
          <button class="flex-1 rounded-lg bg-primary/10 px-3 py-1.5 text-xs font-medium text-primary hover:bg-primary/20 transition-colors">
            配置AI
          </button>
          <button class="flex-1 rounded-lg border px-3 py-1.5 text-xs font-medium text-gray-600 hover:bg-gray-50 transition-colors">
            预览
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Video, Brain, Move } from 'lucide-vue-next'

const channelList = ref([
  { id: 1, device_id: 1, device_name: '大门摄像头', channel_no: 1, channel_name: '大门入口主画面', online_status: 1, ai_enabled: 1, ptz_enabled: 1 },
  { id: 2, device_id: 2, device_name: '仓库摄像头', channel_no: 1, channel_name: '仓库A区入口', online_status: 1, ai_enabled: 1, ptz_enabled: 0 },
  { id: 3, device_id: 3, device_name: '车间摄像头', channel_no: 1, channel_name: '车间生产线A', online_status: 0, ai_enabled: 1, ptz_enabled: 1 },
  { id: 4, device_id: 3, device_name: '车间摄像头', channel_no: 2, channel_name: '车间生产线B', online_status: 0, ai_enabled: 0, ptz_enabled: 1 },
  { id: 5, device_id: 3, device_name: '车间摄像头', channel_no: 3, channel_name: '车间质检区', online_status: 1, ai_enabled: 1, ptz_enabled: 0 },
  { id: 6, device_id: 3, device_name: '车间摄像头', channel_no: 4, channel_name: '车间出口', online_status: 1, ai_enabled: 0, ptz_enabled: 0 },
  { id: 7, device_id: 4, device_name: '停车场入口', channel_no: 1, channel_name: '停车场入口', online_status: 1, ai_enabled: 1, ptz_enabled: 1 },
  { id: 8, device_id: 4, device_name: '停车场入口', channel_no: 2, channel_name: '停车场内部', online_status: 1, ai_enabled: 0, ptz_enabled: 0 },
])
</script>
