import request from './request'

export function getPresets(channelId: number) {
  return request.get(`/channels/${channelId}/ptz/presets`)
}

export function sendDirection(channelId: number, data: { action: string; speed?: number; duration?: number; direction?: string }) {
  return request.post(`/channels/${channelId}/ptz/direction`, data)
}

export function callPreset(channelId: number, presetNo: number) {
  return request.post(`/channels/${channelId}/ptz/presets/${presetNo}/call`)
}

export function savePreset(channelId: number, data: { preset_no: number; name: string }) {
  return request.post(`/channels/${channelId}/ptz/presets`, data)
}

export function deletePreset(channelId: number, presetNo: number) {
  return request.delete(`/channels/${channelId}/ptz/presets/${presetNo}`)
}

export function zoomControl(channelId: number, data: { action: string; speed?: number }) {
  return request.post(`/channels/${channelId}/ptz/zoom`, data)
}

export function focusControl(channelId: number, data: { action: string; speed?: number }) {
  return request.post(`/channels/${channelId}/ptz/focus`, data)
}
