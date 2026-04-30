<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">录像回放</h1>
    </div>

    <div class="flex gap-4">
      <div class="w-52 shrink-0 rounded-lg border border-slate-200 bg-white p-3">
        <h3 class="mb-2 text-xs font-medium text-slate-500">通道选择</h3>
        <div class="space-y-0.5">
          <div
            v-for="ch in channels"
            :key="ch.id"
            :class="['flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-sm', selectedChannelId === ch.id ? 'bg-primary/5 text-primary' : 'text-slate-700 hover:bg-slate-50']"
            @click="selectChannel(ch)"
          >
            <span :class="['h-1.5 w-1.5 rounded-full', ch.online_status === 1 ? 'bg-emerald-500' : 'bg-slate-300']"></span>
            <span class="truncate text-xs">{{ ch.channel_name }}</span>
          </div>
          <div v-if="!channels.length" class="py-4 text-center text-xs text-slate-400">暂无通道</div>
        </div>

        <div class="mt-3 border-t border-slate-100 pt-3">
          <label class="mb-1.5 block text-[11px] font-medium text-slate-500">日期选择</label>
          <input v-model="selectedDate" type="date" class="w-full rounded-md border border-slate-200 px-2.5 py-1.5 text-xs outline-none focus:border-primary" @change="searchRecordings" />
        </div>
      </div>

      <div class="flex-1 space-y-3">
        <div class="relative overflow-hidden rounded-md bg-slate-900">
          <VideoPlayer
            v-if="selectedChannelId"
            :channel-id="selectedChannelId"
            :channel-name="selectedChannelName"
            :auto-play="false"
            @snapshot="handleSnapshot"
          />
          <div v-else class="flex aspect-video items-center justify-center text-slate-600">
            <div class="text-center">
              <Film class="mx-auto h-10 w-10 opacity-20" />
              <p class="mt-1.5 text-xs text-slate-500">请选择通道开始回放</p>
            </div>
          </div>
        </div>

        <div class="rounded-lg border border-slate-200 bg-white p-3">
          <h3 class="mb-2 text-xs font-medium text-slate-900">录像列表</h3>
          <div class="space-y-1.5">
            <div
              v-for="rec in recordings"
              :key="rec.id"
              class="flex items-center justify-between rounded-md border border-slate-100 px-3 py-2 hover:bg-slate-50 cursor-pointer"
              @click="playRecording(rec)"
            >
              <div>
                <p class="text-xs font-medium text-slate-900">{{ rec.start_time }} - {{ rec.end_time }}</p>
                <p class="text-[11px] text-slate-400">{{ rec.file_size }}</p>
              </div>
              <div class="flex items-center gap-1.5">
                <button class="rounded-md bg-primary/5 px-2 py-0.5 text-[11px] font-medium text-primary hover:bg-primary/10" @click.stop="playRecording(rec)">播放</button>
                <button class="rounded-md bg-slate-50 px-2 py-0.5 text-[11px] font-medium text-slate-500 hover:bg-slate-100" @click.stop="downloadRecording(rec)">下载</button>
              </div>
            </div>
            <div v-if="!recordings.length" class="py-6 text-center text-xs text-slate-400">暂无录像数据</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Film } from 'lucide-vue-next'
import VideoPlayer from '@/components/VideoPlayer.vue'
import { getChannelList, getRecordings } from '@/api/channel'
import type { Channel } from '@/types'

const channels = ref<Channel[]>([])
const selectedChannelId = ref<number>(0)
const selectedDate = ref(new Date().toISOString().slice(0, 10))
const recordings = ref<any[]>([])

const selectedChannelName = computed(() => channels.value.find(c => c.id === selectedChannelId.value)?.channel_name || '')

async function loadChannels() {
  try {
    const data = await getChannelList({ page: 1, page_size: 50 }) as any
    channels.value = data?.list || []
  } catch {}
}

function selectChannel(ch: Channel) {
  selectedChannelId.value = ch.id
  searchRecordings()
}

async function searchRecordings() {
  if (!selectedChannelId.value || !selectedDate.value) return
  try {
    const start = `${selectedDate.value} 00:00:00`
    const end = `${selectedDate.value} 23:59:59`
    const data = await getRecordings(selectedChannelId.value, start, end) as any
    recordings.value = Array.isArray(data) ? data : (data?.list || [])
  } catch {}
}

function playRecording(_rec: any) {}
function downloadRecording(_rec: any) {}
function handleSnapshot(dataUrl: string) {
  const link = document.createElement('a')
  link.href = dataUrl
  link.download = `snapshot_${Date.now()}.jpg`
  link.click()
}

onMounted(loadChannels)
</script>
