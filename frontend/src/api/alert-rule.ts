import request from './request'

export interface AlertRule {
  id: number
  rule_name: string
  detect_types: string[]
  channel_ids?: number[]
  confidence_min: number
  time_start?: string
  time_end?: string
  alert_level: number
  suppress_enabled: number
  suppress_duration?: number
  notify_internal: number
  notify_websocket: number
  notify_webhook: number
  webhook_url?: string
  status: number
  created_at: string
}

interface CreateAlertRuleData {
  rule_name: string
  detect_types: string[]
  channel_ids?: number[]
  confidence_min?: number
  time_start?: string
  time_end?: string
  alert_level: number
  suppress_enabled?: number
  suppress_duration?: number
  notify_internal?: number
  notify_websocket?: number
  notify_webhook?: number
  webhook_url?: string
}

// 获取告警规则列表
export function getAlertRuleList(params?: { page?: number; page_size?: number }) {
  return request.get<any, { list: AlertRule[]; total: number }>('/alert-rules', { params })
}

// 获取规则详情
export function getAlertRuleDetail(id: number) {
  return request.get<any, AlertRule>(`/alert-rules/${id}`)
}

// 创建告警规则
export function createAlertRule(data: CreateAlertRuleData) {
  return request.post<any, AlertRule>('/alert-rules', data)
}

// 更新告警规则
export function updateAlertRule(id: number, data: Partial<CreateAlertRuleData>) {
  return request.put<any, AlertRule>(`/alert-rules/${id}`, data)
}

// 删除告警规则
export function deleteAlertRule(id: number) {
  return request.delete(`/alert-rules/${id}`)
}
