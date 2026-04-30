<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-lg font-semibold text-slate-900">通道管理</h1>
      <div class="flex items-center gap-2">
        <input v-model="keyword" type="text" placeholder="搜索通道名称" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary focus:ring-1 focus:ring-primary/20" @keyup.enter="searchChannels" />
        <select v-model="filterStatus" class="rounded-md border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-primary">
          <option :value="-1">全部状态</option>
          <option :value="1">在线</option>
          <option :value="0">离线</option>
        </select>
      </div>
    </div>

    <div class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/80 text-left text-xs font-medium text-slate-500">
            <th class="px-4 py-3">通道名称</th>
            <th class="px-4 py-3">所属设备</th>
            <th class="px-4 py-3">通道号</th>
            <th class="px-4 py-3">状态</th>
            <th class="px-4 py-3">AI检测</th>
            <th class="px-4 py-3">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="ch in channelList" :key="ch.id" class="hover:bg-slate-50/50">
            <td class="px-4 py-3 text-sm font-medium text-slate-900">{{ ch.channel_name }}</td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ ch.device_name }}</td>
            <td class="px-4 py-3 text-sm text-slate-500">{{ ch.channel_no }}</td>
            <td class="px-4 py-3">
              <span :class="['inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium', ONLINE_STATUS_MAP[ch.online_status]?.bgColor, ONLINE_STATUS_MAP[ch.online_status]?.textColor]">
                <span :class="['h-1.5 w-1.5 rounded-full', ONLINE_STATUS_MAP[ch.online_status]?.dotColor]"></span>
                {{ ONLINE_STATUS_MAP[ch.online_status]?.label }}
              </span>
            </td>
            <td class="px-4 py-3">
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', ch.ai_enabled ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-50 text-slate-500']">
                {{ ch.ai_enabled ? '已启用' : '未启用' }}
              </span>
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center gap-3">
                <button class="text-xs text-primary hover:text-primary-dark" @click="previewChannel(ch)">预览</button>
                <button class="text-xs text-blue-600 hover:text-blue-700" @click="configAI(ch)">配置AI</button>
              </div>
            </td>
          </tr>
          <tr v-if="!channelList.length">
            <td colspan="6" class="px-4 py-10 text-center text-sm text-slate-400">暂无通道数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="total > pageSize" class="flex items-center justify-between">
      <span class="text-xs text-slate-400">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page--">上一页</button>
        <span class="text-xs text-slate-500">{{ page }} / {{ totalPages }}</span>
        <button :disabled="page >= totalPages" class="rounded-md border border-slate-200 px-2.5 py-1 text-xs disabled:opacity-40 hover:bg-slate-50" @click="page++">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getChannelList } from '@/api/channel'
import { ONLINE_STATUS_MAP } from '@/lib/constants'
import type { Channel } from '@/types'

const router = useRouter()
const channelList = ref<Channel[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const filterStatus = ref(-1)

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

async function loadChannels() {
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (keyword.value) params.keyword = keyword.value
    if (filterStatus.value >= 0) params.online_status = filterStatus.value
    const data = await getChannelList(params) as any
    channelList.value = data?.list || []
    total.value = data?.total || 0
  } catch {}
}

function searchChannels() { page.value = 1; loadChannels() }
function previewChannel(_ch: Channel) { router.push('/monitor') }
function configAI(_ch: Channel) { router.push('/ai-config') }

watch([filterStatus], () => { page.value = 1; loadChannels() })
watch(page, loadChannels)
onMounted(loadChannels)
</script>
