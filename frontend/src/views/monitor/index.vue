<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">实时监控</h1>
      <div class="flex items-center gap-3">
        <div class="flex rounded-lg border bg-white p-0.5">
          <button
            v-for="layout in gridLayouts" :key="layout"
            :class="['rounded-md px-3 py-1.5 text-sm font-medium transition-colors', gridMode === layout ? 'bg-primary text-white' : 'text-gray-600 hover:bg-gray-100']"
            @click="gridMode = layout"
          >{{ layout }}画面</button>
        </div>
        <button class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-dark transition-colors" @click="loadChannels">刷新</button>
      </div>
    </div>

    <div class="flex gap-4">
      <div class="w-56 shrink-0 rounded-xl border bg-white p-4 shadow-sm">
        <h3 class="mb-3 text-sm font-semibold text-gray-900">通道列表</h3>
        <div class="space-y-1">
          <div
            v-for="ch in channels"
            :key="ch.id"
            :class="['flex cursor-pointer items-center gap-2 rounded-lg px-3 py-2 text-sm transition-colors', selectedChannelId === ch.id ? 'bg-primary/10 text-primary' : 'text-gray-700 hover:bg-gray-50']"
            @click="selectedChannelId = ch.id"
          >
            <span :class="['h-2 w-2 rounded-full', ch.online_status === 1 ? 'bg-green-500' : 'bg-red-400']"></span>
            <span class="truncate">{{ ch.channel_name }}</span>
          </div>
          <div v-if="!channels.length" class="py-4 text-center text-xs text-gray-400">暂无通道</div>
        </div>
      </div>

      <div class="flex-1">
        <div :class="gridClass" class="gap-3">
          <div
            v-for="slot in gridSlots"
            :key="slot"
            class="relative overflow-hidden rounded-xl bg-gray-900"
          >
            <VideoPlayer
              v-if="getChannelForSlot(slot)"
              :channel-id="getChannelForSlot(slot)!.id"
              :channel-name="getChannelForSlot(slot)!.channel_name"
              :ptz-enabled="getChannelForSlot(slot)!.ptz_enabled === 1"
              :auto-play="true"
              @toggle-ptz="togglePtz(getChannelForSlot(slot)!.id)"
              @snapshot="handleSnapshot"
            />
            <div v-else class="flex aspect-video items-center justify-center text-gray-600">
              <div class="text-center">
                <Video class="mx-auto h-12 w-12 opacity-20" />
                <p class="mt-2 text-xs text-gray-500">空闲通道</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="ptzChannelId" class="flex justify-end">
      <PtzControl :channel-id="ptzChannelId" @command="handlePtzCommand" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Video } from 'lucide-vue-next'
import VideoPlayer from '@/components/VideoPlayer.vue'
import PtzControl from '@/components/PtzControl.vue'
import { getChannelList } from '@/api/channel'
import type { Channel } from '@/types'

const channels = ref<Channel[]>([])
const selectedChannelId = ref<number>(0)
const gridMode = ref(4)
const gridLayouts = [1, 4, 9, 16]
const ptzChannelId = ref<number>(0)

const gridClass = computed(() => {
  const map: Record<number, string> = { 1: 'grid-cols-1', 4: 'grid-cols-2', 9: 'grid-cols-3', 16: 'grid-cols-4' }
  return `grid ${map[gridMode.value] || 'grid-cols-2'}`
})

const gridSlots = computed(() => Array.from({ length: gridMode.value }, (_, i) => i))

function getChannelForSlot(slot: number): Channel | undefined {
  return channels.value[slot]
}

function togglePtz(channelId: number) {
  ptzChannelId.value = ptzChannelId.value === channelId ? 0 : channelId
}

function handleSnapshot(dataUrl: string) {
  const link = document.createElement('a')
  link.href = dataUrl
  link.download = `snapshot_${Date.now()}.jpg`
  link.click()
}

function handlePtzCommand(_cmd: any) {}

async function loadChannels() {
  try {
    const data = await getChannelList({ page: 1, page_size: 16, online_status: 1 }) as any
    channels.value = data?.list || []
  } catch {}
}

onMounted(loadChannels)
