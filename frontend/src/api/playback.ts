import request from './request'

export interface RecordingSegment {
  id: number
  channel_id: number
  start_time: string
  end_time: string
  file_size: number
  duration_seconds: number
  storage_type: string
  file_path: string
}

export interface PlaybackUrl {
  url: string
  protocol: string
  expires_at: string
}

export function getPlaybackUrl(channelId: number, startTime: string, endTime: string) {
  return request.get(`/channels/${channelId}/playback`, {
    params: { start_time: startTime, end_time: endTime },
  })
}

export function getRecordingSegments(
  channelId: number,
  params?: { start_date?: string; end_date?: string }
) {
  return request.get(`/channels/${channelId}/recordings`, { params })
}

export function downloadRecording(channelId: number, recordingId: number) {
  return request.get(
    `/channels/${channelId}/recordings/${recordingId}/download`,
    { responseType: 'blob' }
  )
}

export function deleteRecording(channelId: number, recordingId: number) {
  return request.delete(`/channels/${channelId}/recordings/${recordingId}`)
}
