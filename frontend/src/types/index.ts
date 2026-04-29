export interface User {
  id: number
  username: string
  nickname: string
  email: string
  phone: string
  avatar?: string
  status: number
  role_id?: number
  role_name?: string
  dept_id?: number
  dept_name?: string
  created_at: string
}

export interface LoginRequest {
  username: string
  password: string
  captcha_id?: string
  captcha_code?: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  expires_in: number
  user: UserInfo
}

export interface UserInfo {
  id: number
  username: string
  nickname: string
  email: string
  phone: string
  avatar?: string
  roles: string[]
  permissions: string[]
}

export interface CreateUserRequest {
  username: string
  password: string
  nickname: string
  email?: string
  phone?: string
  role_id?: number
  dept_id?: number
  status?: number
}

export interface UpdateUserRequest {
  nickname?: string
  email?: string
  phone?: string
  role_id?: number
  dept_id?: number
  status?: number
}

export interface ChangePasswordRequest {
  old_password: string
  new_password: string
  confirm_password: string
}

export interface Role {
  id: number
  role_name: string
  role_code: string
  status: number
  remark: string
  menu_ids?: number[]
  created_at: string
}

export interface CreateRoleRequest {
  role_name: string
  role_code: string
  status?: number
  remark?: string
  menu_ids?: number[]
}

export interface Permission {
  id: number
  name: string
  code: string
  type: number
  parent_id: number
  sort_order: number
  children?: Permission[]
}

export interface DeptNode {
  id: number
  name: string
  parent_id: number
  leader: string
  phone: string
  sort_order: number
  user_count: number
  device_count: number
  channel_count: number
  children_count: number
  children?: DeptNode[]
}

export interface DeptMember {
  id: number
  username: string
  real_name: string
  avatar: string
  role_name: string
  phone: string
  email: string
  status: number
  created_at: string
}

export interface Device {
  id: number
  device_code: string
  device_name: string
  device_type: number
  protocol: string
  manufacturer: string
  model: string
  ip_address: string
  port: number
  username?: string
  channel_count: number
  online_status: number
  ptz_enabled: number
  voice_enabled: number
  dept_id: number
  location: string
  longitude?: number
  latitude?: number
  status: number
  created_at: string
}

export interface CreateDeviceRequest {
  device_code: string
  device_name: string
  device_type?: number
  protocol: string
  manufacturer?: string
  model?: string
  ip_address: string
  port: number
  username?: string
  password?: string
  channel_count?: number
  ptz_enabled?: number
  voice_enabled?: number
  dept_id?: number
  location?: string
}

export interface Channel {
  id: number
  device_id: number
  device_name: string
  channel_no: number
  channel_name: string
  stream_url?: string
  online_status: number
  ai_enabled: number
  ptz_enabled: number
  status: number
}

export type AlertLevel = 1 | 2 | 3 | 4
export type AlertStatus = 0 | 1 | 2

export interface Alert {
  id: number
  alert_no: string
  alert_type: string
  channel_id: number
  channel_name: string
  device_name: string
  alert_level: AlertLevel
  alert_title: string
  alert_content: string
  confidence: number
  snapshot_url: string
  video_url?: string
  bbox: number[]
  location: string
  status: AlertStatus
  handler?: string
  handle_time?: string
  created_at: string
}

export interface AlertRule {
  id: number
  rule_name: string
  detect_types: string[]
  channel_ids?: number[]
  confidence_min: number
  time_start?: string
  time_end?: string
  alert_level: AlertLevel
  suppress_enabled: number
  suppress_duration?: number
  notify_internal: number
  notify_websocket: number
  notify_webhook: number
  webhook_url?: string
  status: number
  created_at: string
}

export interface CreateAlertRuleRequest {
  rule_name: string
  detect_types: string[]
  channel_ids?: number[]
  confidence_min?: number
  time_start?: string
  time_end?: string
  alert_level: AlertLevel
  suppress_enabled?: number
  suppress_duration?: number
  notify_internal?: number
  notify_websocket?: number
  notify_webhook?: number
  webhook_url?: string
}

export interface AlertStats {
  total: number
  pending: number
  confirmed: number
  handled: number
}

export interface AlertListParams {
  alert_type?: string
  alert_level?: number
  status?: number
  channel_id?: number
  start_time?: string
  end_time?: string
  keyword?: string
  page?: number
  page_size?: number
}

export interface AIConfig {
  channel_id: number
  ai_enabled: boolean
  detect_person: boolean
  detect_vehicle: boolean
  detect_helmet: boolean
  detect_vest: boolean
  detect_intrusion: boolean
  detect_smoke_fire: boolean
  detect_area_occupancy: boolean
  detect_loitering: boolean
  detect_fall: boolean
  confidence_min: number
  detect_interval: number
  schedule_config?: {
    enabled: boolean
    start_time: string
    end_time: string
    weekdays: number[]
  }
  alert_suppress_duration: number
  roi_regions: ROIRegion[]
}

export interface ROIRegion {
  id?: number
  name: string
  type: 'detection' | 'exclusion'
  polygon: Array<{ x: number; y: number }>
  enabled: boolean
}

export interface DetectionResult {
  class_id: number
  class_name: string
  confidence: number
  bbox: [number, number, number, number]
}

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

export interface PtzCommand {
  action: 'up' | 'down' | 'left' | 'left_up' | 'left_down' | 'right' | 'right_up' | 'right_down' | 'stop' | 'zoom_in' | 'zoom_out' | 'focus_near' | 'focus_far'
  speed?: number
  duration?: number
}

export interface Preset {
  preset_no: number
  name: string
}

export interface DashboardStats {
  total_devices: number
  online_devices: number
  offline_devices: number
  total_channels: number
  active_channels: number
  today_detections: number
  today_alerts: number
  total_alerts: number
  unresolved_alerts: number
  cpu_usage: number
  memory_usage: number
  gpu_usage: number
  disk_usage: number
}

export interface OperationLog {
  id: number
  operator_id: number
  operator_name: string
  module: string
  action: string
  content: string
  ip_address: string
  user_agent: string
  created_at: string
}

export interface SystemConfig {
  id: number
  config_key: string
  config_value: string
  config_group: string
  description: string
}

export interface PageParams {
  page: number
  page_size: number
}

export interface PaginatedData<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}

export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
  timestamp: number
  request_id: string
}
