import request from './request'

export function getOverview() {
  return request.get('/statistics/dashboard')
}

export function getDetectionStats(params?: { start_date?: string; end_date?: string }) {
  return request.get('/statistics/detection', { params })
}

export function getDeviceOnlineRate() {
  return request.get('/statistics/device-online')
}

export function getAlertStatistics(params?: { start_date?: string; end_date?: string }) {
  return request.get('/alerts/statistics', { params })
}
