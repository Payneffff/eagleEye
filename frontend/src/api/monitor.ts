import request from './request'

export interface StreamStatus {
  channel_id: number
  status: 'online' | 'offline' | 'error'
  protocol: string
  resolution: string
  fps: number
  bitrate: number
}

export interface MonitorSnapshot {
  channel_id: number
  image_base64: string
  timestamp: string
  detections?: Array<{
    bbox: number[]
    class_name: string
    confidence: number
  }>
}

export function getStreamStatus(channelId: number) {
  return request.get(`/channels/${channelId}/stream/status`)
}

export function getAllStreamStatus() {
  return request.get('/channels/stream/status')
}

export function takeSnapshot(channelId: number) {
  return request.post(`/channels/${channelId}/snapshot`)
}

export function getAiOverlay(channelId: number) {
  return request.get(`/channels/${channelId}/ai/overlay`)
}
