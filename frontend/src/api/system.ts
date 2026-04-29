import request from './request'
import type { SystemConfig } from '@/types'

export interface DictItem {
  id: number
  dict_type: string
  dict_code: string
  dict_value: string
  sort_order: number
  status: number
  remark: string
}

export function getSystemConfig() {
  return request.get('/system/config')
}

export function updateSystemConfig(data: Partial<SystemConfig>) {
  return request.put('/system/config', data)
}

export function getServiceStatus() {
  return request.get('/system/services/status')
}

export function getServerResources() {
  return request.get('/system/resources')
}

export function getDicts() {
  return request.get('/system/dicts')
}

export function getDictsByType(type: string) {
  return request.get(`/system/dicts/${type}`)
}
