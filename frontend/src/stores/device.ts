import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Device } from '@/types'
import { getDeviceList } from '@/api/device'

export const useDeviceStore = defineStore('device', () => {
  const devices = ref<Device[]>([])
  const total = ref(0)
  const loading = ref(false)
  const selectedDevice = ref<Device | null>(null)

  const onlineDevices = computed(() => devices.value.filter(d => d.online_status === 1))
  const offlineDevices = computed(() => devices.value.filter(d => d.online_status === 0))
  const onlineRate = computed(() => devices.value.length ? Math.round(onlineDevices.value.length / devices.value.length * 100) : 0)

  async function fetchList(params?: Record<string, any>) {
    loading.value = true
    try {
      const res = await getDeviceList(params) as any
      devices.value = res?.list || []
      total.value = res?.total || 0
    } finally {
      loading.value = false
    }
  }

  function select(device: Device | null) {
    selectedDevice.value = device
  }

  return { devices, total, loading, selectedDevice, onlineDevices, offlineDevices, onlineRate, fetchList, select }
})
