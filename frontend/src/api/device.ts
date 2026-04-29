import request from './request'

export interface Device {
  id: number
  device_code: string
  device_name: string
  device_type: number
  protocol: string
  manufacturer: string
  model: string
  ip_addr: string
  port: number
  username?: string
  channel_count: number
  online_status: number
  ptz_enabled: number
  voice_enabled: number
  dept_id: number
  location: string
  longitude?: number
  latitude?: number
  status: number
  created_at: string
}

interface CreateDeviceData {
  device_code: string
  device_name: string
  device_type?: number
  protocol: string
  manufacturer?: string
  model?: string
  ip_addr: string
  port: number
  username?: string
  password?: string
  channel_count?: number
  ptz_enabled?: number
  voice_enabled?: number
  dept_id?: number
  location?: string
}

// 获取设备列表
export function getDeviceList(params?: {
  page?: number
  page_size?: number
  keyword?: string
  protocol?: string
  online_status?: number
}) {
  return request.get<any, { list: Device[]; total: number }>('/devices', { params })
}

// 获取设备详情
export function getDeviceDetail(id: number) {
  return request.get<any, Device>(`/devices/${id}`)
}

// 创建设备
export function createDevice(data: CreateDeviceData) {
  return request.post<any, Device>('/devices', data)
}

// 更新设备
export function updateDevice(id: number, data: Partial<CreateDeviceData>) {
  return request.put<any, Device>(`/devices/${id}`, data)
}

// 删除设备
export function deleteDevice(id: number) {
  return request.delete(`/devices/${id}`)
}

// 刷新设备状态
export function refreshDeviceStatus(id: number) {
  return request.post<any, Device>(`/devices/${id}/refresh-status`)
}

// 批量导入设备
export function importDevices(devices: CreateDeviceData[]) {
  return request.post('/devices/import', { devices })
}
