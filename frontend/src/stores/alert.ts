import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Alert, AlertStats } from '@/types'
import { getAlerts, ackAlert as ackAlertApi, handleAlert as handleAlertApi } from '@/api/alert'

export const useAlertStore = defineStore('alert', () => {
  const alerts = ref<Alert[]>([])
  const stats = ref<AlertStats>({ total: 0, pending: 0, confirmed: 0, handled: 0 })
  const unreadCount = computed(() => alerts.value.filter(a => a.status === 0).length)
  const wsConnected = ref(false)

  async function fetchList(params?: Record<string, any>) {
    const res = await getAlerts(params as any) as any
    alerts.value = res?.list || []
    if (res?.stats) {
      stats.value = res.stats
    }
  }

  function addAlert(alert: Alert) {
    alerts.value.unshift(alert)
    stats.value.total++
    if (alert.status === 0) stats.value.pending++
  }

  async function ackAlert(id: number) {
    await ackAlertApi(id)
    const alert = alerts.value.find(a => a.id === id)
    if (alert && alert.status === 0) {
      alert.status = 1
      stats.value.pending--
      stats.value.confirmed++
    }
  }

  async function handleAlert(id: number, remark?: string) {
    await handleAlertApi(id, { status: 2, remark })
    const alert = alerts.value.find(a => a.id === id)
    if (alert) {
      if (alert.status === 0) stats.value.pending--
      else if (alert.status === 1) stats.value.confirmed--
      alert.status = 2
      stats.value.handled++
    }
  }

  return { alerts, stats, unreadCount, wsConnected, fetchList, addAlert, ackAlert, handleAlert }
})
