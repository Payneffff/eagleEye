import request from './request'
import type { Device, CreateDeviceRequest, PaginatedData } from '@/types'

export function getDeviceList(params?: {
  page?: number
  page_size?: number
  keyword?: string
  protocol?: string
  online_status?: number
  dept_id?: number
}) {
  return request.get<any, PaginatedData<Device>>('/devices', { params })
}

export function getDeviceDetail(id: number) {
  return request.get<any, Device>(`/devices/${id}`)
}

export function createDevice(data: CreateDeviceRequest) {
  return request.post<any, Device>('/devices', data)
}

export function updateDevice(id: number, data: Partial<CreateDeviceRequest>) {
  return request.put<any, Device>(`/devices/${id}`, data)
}

export function deleteDevice(id: number) {
  return request.delete(`/devices/${id}`)
}

export function refreshDeviceStatus(id: number) {
  return request.post<any, Device>(`/devices/${id}/refresh-status`)
}

export function importDevices(formData: FormData) {
  return request.post('/devices/import', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}
