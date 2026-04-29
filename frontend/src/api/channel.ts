import request from './request'

export interface Channel {
  id: number
  device_id: number
  channel_no: number
  channel_name: string
  stream_url?: string
  online_status: number
  ai_enabled: number
  ptz_enabled: number
  status: number
}

// 获取设备下的通道列表
export function getChannelListByDevice(deviceId: number) {
  return request.get<any, Channel[]>(`/devices/${deviceId}/channels`)
}

// 更新通道信息
export function updateChannel(id: number, data: Partial<Channel>) {
  return request.put<any, Channel>(`/channels/${id}`, data)
}

// 获取通道AI配置
export function getChannelAIConfig(channelId: number) {
  return request.get<any, any>(`/channels/${channelId}/ai-config`)
}

// 保存通道AI配置
export function saveChannelAIConfig(channelId: number, data: any) {
  return request.put(`/channels/${channelId}/ai-config`, data)
}

// 获取视频流地址
export function getStreamURL(channelId: number, protocol = 'flv') {
  return request.get<any, { play_url: string; expires_at: number }>(
    `/channels/${channelId}/stream-url`,
    { params: { protocol } }
  )
}

// 开始录制
export function startRecord(channelId: number) {
  return request.post(`/channels/${channelId}/record/start`)
}

// 停止录制
export function stopRecord(channelId: number) {
  return request.post(`/channels/${channelId}/record/stop`)
}

// 截图
export function takeSnapshot(channelId: number) {
  return request.post<any, { snapshot_url: string; timestamp: string }>(
    `/channels/${channelId}/snapshot`
  )
}

// 获取录像列表
export function getRecordings(channelId: number, startTime: string, endTime: string) {
  return request.get(`/channels/${channelId}/recordings`, {
    params: { start_time: startTime, end_time: endTime }
  })
}
