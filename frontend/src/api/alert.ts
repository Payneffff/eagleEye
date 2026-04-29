import request from './request'

export interface AlertItem {
  id: number
  alert_no: string
  alert_type: string
  channel_id: number
  channel_name: string
  title: string
  content: string
  level: 'critical' | 'warning' | 'info'
  status: 'pending' | 'acknowledged' | 'handled'
  confidence: number
  snapshot_url: string
  bbox: number[]
  handler_name: string
  handled_at: string | null
  created_at: string
}

export interface AlertListParams {
  alert_type?: string
  level?: string
  status?: string
  start_date?: string
  end_date?: string
  keyword?: string
  operator_id?: number
  page?: number
  page_size?: number
}

export interface AlertStatParams {
  start_date?: string
  end_date?: string
}

export interface AlertTrendItem {
  date: string
  count: number
  critical_count: number
  warning_count: number
}

export interface AlertTypeDist {
  type: string
  name: string
  count: number
  percentage: number
}

export interface ChannelAlertRank {
  channel_id: number
  channel_name: string
  alert_count: number
}

export function getAlerts(params: AlertListParams) {
  return request.get('/alerts', { params })
}

export function getAlertDetail(id: number) {
  return request.get(`/alerts/${id}`)
}

export function ackAlert(id: number, data?: { remark?: string }) {
  return request.post(`/alerts/${id}/ack`, data)
}

export function handleAlert(id: number, data?: { remark?: string }) {
  return request.post(`/alerts/${id}/handle`, data)
}

export function getAlertHistory(params: AlertListParams) {
  return request.get('/alerts/history', { params })
}

export function getAlertTrend(params: AlertStatParams) {
  return request.get('/alerts/trend', { params })
}

export function getAlertTypeDistribution(params: AlertStatParams) {
  return request.get('/alerts/distribution', { params })
}

export function getChannelAlertRank(params: AlertStatParams & { limit?: number }) {
  return request.get('/alerts/channel-rank', { params })
}

export function getAlertEfficiency(params: AlertStatParams) {
  return request.get('/alerts/efficiency', { params })
}
