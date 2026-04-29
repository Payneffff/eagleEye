import request from './request'

export interface DetectionRecordParams {
  channel_id?: number
  detect_type?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export function getDetectionRecords(params: DetectionRecordParams) {
  return request.get('/statistics/detection', { params })
}

export function getDetectionStats(params?: { start_date?: string; end_date?: string }) {
  return request.get('/statistics/detection', { params })
}

export function exportDetectionRecords(params: DetectionRecordParams) {
  return request.get('/system/logs/export', { params, responseType: 'blob' })
}
