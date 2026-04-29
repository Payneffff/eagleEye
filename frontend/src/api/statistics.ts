import request from './request'

export interface OverviewStats {
  total_devices: number
  online_devices: number
  offline_devices: number
  total_channels: number
  active_channels: number
  today_detections: number
  today_alerts: number
  total_alerts: number
  unresolved_alerts: number
}

export interface WeeklyTrendItem {
  date: string
  detections: number
  alerts: number
}

export interface DeviceOnlineRate {
  online: number
  offline: number
  unknown: number
}

export interface DetectTypeRank {
  type: string
  name: string
  count: number
}

export interface HourlyHeatmapData {
  hour: number
  weekday: number
  count: number
}

export function getOverview() {
  return request.get('/statistics/overview')
}

export function getWeeklyTrend(params?: { start_date?: string; end_date?: string }) {
  return request.get('/statistics/weekly-trend', { params })
}

export function getDeviceOnlineRate() {
  return request.get('/statistics/device-online-rate')
}

export function getDetectTypeRank(params?: { limit?: number }) {
  return request.get('/statistics/detect-type-rank', { params })
}

export function getHourlyHeatmap(params?: { start_date?: string; end_date?: string }) {
  return request.get('/statistics/hourly-heatmap', { params })
}
