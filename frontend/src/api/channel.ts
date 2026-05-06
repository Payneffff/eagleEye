import request from './request'
import type { Channel, AIConfig, PaginatedData } from '@/types'

export function getChannelList(params?: { page?: number; page_size?: number; device_id?: number; online_status?: number }) {
  return request.get<any, PaginatedData<Channel>>('/channels', { params })
}

export function getChannelListByDevice(deviceId: number) {
  return request.get<any, Channel[]>(`/devices/${deviceId}/channels`)
}

export function updateChannel(id: number, data: Partial<Channel>) {
  return request.put<any, Channel>(`/channels/${id}`, data)
}

export function getChannelAIConfig(channelId: number) {
  return request.get<any, AIConfig>(`/channels/${channelId}/ai-config`)
}

export function getAIConfigList(params?: { page?: number; page_size?: number }) {
  return request.get<any, PaginatedData<AIConfig>>('/ai-config', { params })
}

export function saveChannelAIConfig(channelId: number, data: Partial<AIConfig>) {
  return request.put(`/channels/${channelId}/ai-config`, data)
}

export function batchSaveAIConfig(data: { channel_ids: number[]; config: Partial<AIConfig> }) {
  return request.post('/ai-config/batch', data)
}

export function getDetectTypes() {
  return request.get('/ai-config/detect-types')
}

export function createDetectType(data: Partial<{ code: string; name: string; category: string; icon: string; description: string; color: string; sort_order: number }>) {
  return request.post('/ai-config/detect-types', data)
}

export function updateDetectType(id: number, data: Partial<{ name: string; category: string; icon: string; description: string; color: string; sort_order: number; status: number }>) {
  return request.put(`/ai-config/detect-types/${id}`, data)
}

export function deleteDetectType(id: number) {
  return request.delete(`/ai-config/detect-types/${id}`)
}

export function getStreamURL(channelId: number, protocol: string = 'flv') {
  return request.get<any, { play_url: string; expires_at: number }>(
    `/channels/${channelId}/stream-url`,
    { params: { protocol } }
  )
}

export function startRecord(channelId: number) {
  return request.post(`/channels/${channelId}/record/start`)
}

export function stopRecord(channelId: number) {
  return request.post(`/channels/${channelId}/record/stop`)
}

export function takeSnapshot(channelId: number) {
  return request.post<any, { snapshot_url: string; timestamp: string }>(
    `/channels/${channelId}/snapshot`
  )
}

export function getRecordings(channelId: number, startTime: string, endTime: string) {
  return request.get(`/channels/${channelId}/recordings`, {
    params: { start_time: startTime, end_time: endTime }
  })
}
