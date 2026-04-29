import request from './request'

export interface OperationLogParams {
  module?: string
  operation_type?: string
  username?: string
  start_date?: string
  end_date?: string
  keyword?: string
  page?: number
  page_size?: number
}

export function getOperationLogs(params: OperationLogParams) {
  return request.get('/system/logs', { params })
}

export function getOperationModules() {
  return request.get('/system/dicts/log_module')
}

export function exportOperationLogs(params: OperationLogParams) {
  return request.get('/system/logs/export', { params, responseType: 'blob' })
}
