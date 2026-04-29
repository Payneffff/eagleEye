import request from './request'
import type { AlertRule, CreateAlertRuleRequest, PaginatedData } from '@/types'

export function getAlertRuleList(params?: { page?: number; page_size?: number }) {
  return request.get<any, PaginatedData<AlertRule>>('/alert-rules', { params })
}

export function getAlertRuleDetail(id: number) {
  return request.get<any, AlertRule>(`/alert-rules/${id}`)
}

export function createAlertRule(data: CreateAlertRuleRequest) {
  return request.post<any, AlertRule>('/alert-rules', data)
}

export function updateAlertRule(id: number, data: Partial<CreateAlertRuleRequest>) {
  return request.put<any, AlertRule>(`/alert-rules/${id}`, data)
}

export function deleteAlertRule(id: number) {
  return request.delete(`/alert-rules/${id}`)
}

export function toggleAlertRule(id: number, status: number) {
  return request.patch(`/alert-rules/${id}/status`, { status })
}
