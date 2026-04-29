import request from './request'
import type { AlertListParams } from '@/types'

export function getAlerts(params: AlertListParams) {
  return request.get('/alerts', { params })
}

export function getAlertDetail(id: number) {
  return request.get(`/alerts/${id}`)
}

export function ackAlert(id: number, data?: { remark?: string }) {
  return request.post(`/alerts/${id}/ack`, data)
}

export function handleAlert(id: number, data: { status: number; remark?: string }) {
  return request.post(`/alerts/${id}/handle`, data)
}

export function batchHandleAlerts(data: { ids: number[]; status: number; remark?: string }) {
  return request.post('/alerts/batch-handle', data)
}

export function getAlertStatistics(params?: { start_date?: string; end_date?: string }) {
  return request.get('/alerts/statistics', { params })
}
