import request from './request'

export interface OperationLogItem {
  id: number
  operator_id: number
  operator_name: string
  module: string
  action: string
  content: string
  ip_address: string
  user_agent: string
  created_at: string
}

export interface OperationLogParams {
  module?: string
  action?: string
  operator_name?: string
  start_date?: string
  end_date?: string
  keyword?: string
  page?: number
  page_size?: number
}

export function getOperationLogs(params: OperationLogParams) {
  return request.get('/operation-logs', { params })
}

export function getOperationModules() {
  return request.get('/operation-logs/modules')
}
