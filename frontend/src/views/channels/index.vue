<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900">通道管理</h1>
      <div class="flex items-center gap-3">
        <input v-model="keyword" type="text" placeholder="搜索通道名称" class="rounded-lg border border-gray-200 px-4 py-2 text-sm outline-none focus:border-primary" @keyup.enter="searchChannels" />
        <select v-model="filterStatus" class="rounded-lg border border-gray-200 px-3 py-2 text-sm outline-none focus:border-primary">
          <option :value="-1">全部状态</option>
          <option :value="1">在线</option>
          <option :value="0">离线</option>
        </select>
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border bg-white shadow-sm">
      <table class="w-full">
        <thead>
          <tr class="border-b bg-gray-50 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="px-6 py-4">通道名称</th>
            <th class="px-6 py-4">所属设备</th>
            <th class="px-6 py-4">通道号</th>
            <th class="px-6 py-4">状态</th>
            <th class="px-6 py-4">AI检测</th>
            <th class="px-6 py-4">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="ch in channelList" :key="ch.id" class="hover:bg-gray-50 transition-colors">
            <td class="px-6 py-4 font-medium text-gray-900">{{ ch.channel_name }}</td>
            <td class="px-6 py-4 text-sm text-gray-600">{{ ch.device_name }}</td>
            <td class="px-6 py-4 text-sm text-gray-600">{{ ch.channel_no }}</td>
            <td class="px-6 py-4">
              <span :class="['inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium', ONLINE_STATUS_MAP[ch.online_status]?.bgColor, ONLINE_STATUS_MAP[ch.online_status]?.textColor]">
                <span :class="['h-1.5 w-1.5 rounded-full', ONLINE_STATUS_MAP[ch.online_status]?.dotColor]"></span>
                {{ ONLINE_STATUS_MAP[ch.online_status]?.label }}
              </span>
            </td>
            <td class="px-6 py-4">
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', ch.ai_enabled ? 'bg-green-50 text-green-700' : 'bg-gray-100 text-gray-500']">
                {{ ch.ai_enabled ? '已启用' : '未启用' }}
              </span>
            </td>
            <td class="px-6 py-4">
              <div class="flex items-center gap-2">
                <button class="text-sm text-primary hover:text-primary-dark" @click="previewChannel(ch)">预览</button>
                <button class="text-sm text-purple-600 hover:text-purple-700" @click="configAI(ch)">配置AI</button>
              </div>
            </td>
          </tr>
          <tr v-if="!channelList.length">
            <td colspan="6" class="px-6 py-12 text-center text-gray-400">暂无通道数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="total > pageSize" class="flex items-center justify-between">
      <span class="text-sm text-gray-500">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button :disabled="page <= 1" class="rounded-lg border px-3 py-1.5 text-sm disabled:opacity-50 hover:bg-gray-50" @click="page--">上一页</button>
        <span class="text-sm text-gray-600">第 {{ page }} / {{ totalPages }} 页</span>
        <button :disabled="page >= totalPages" class="rounded-lg border px-3 py-1.5 text-sm disabled:opacity-50 hover:bg-gray-50" @click="page++">下一页</button>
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
