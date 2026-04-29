import request from './request'

export interface DetectionRecord {
  id: number
  channel_id: number
  channel_name: string
  detect_type: string
  class_name: string
  confidence: number
  bbox: number[]
  snapshot_url: string
  latency_ms: number
  created_at: string
}

export interface DetectionRecordParams {
  channel_id?: number
  detect_type?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface DetectionStats {
  total: number
  person_count: number
  helmet_count: number
  vest_count: number
  vehicle_count: number
}

export function getDetectionRecords(params: DetectionRecordParams) {
  return request.get('/ai/detection/records', { params })
}

export function getDetectionStats(params?: { start_date?: string; end_date?: string }) {
  return request.get('/ai/detection/stats', { params })
}

export function exportDetectionRecords(params: DetectionRecordParams) {
  return request.get('/ai/detection/records/export', { params, responseType: 'blob' })
}
