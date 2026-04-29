// 用户相关
export interface UserInfo {
  id: number
  username: string
  nickname: string
  avatar: string
}

export interface LoginForm {
  username: string
  password: string
  captcha?: string
}

export interface LoginResponse {
  access_token: string
  token_type: string
  expires_in: number
  user: UserInfo
}

// 通用响应
export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
  timestamp: number
  request_id: string
}

export interface PageData<T> {
  list: T[]
  pagination: {
    page: number
    page_size: number
    total: number
    total_pages: number
    has_next: boolean
    has_prev: boolean
  }
}

// 设备相关
export interface Device {
  id: number
  device_code: string
  device_name: string
  device_type: number
  protocol: string
  manufacturer: string
  model: string
  ip_addr: string
  port: number
  channel_count: number
  online_status: number
  ptz_enabled: number
  dept_id: number
  location: string
  status: number
  created_at: string
}

// 通道相关
export interface Channel {
  id: number
  device_id: number
  channel_no: number
  channel_name: string
  stream_url: string
  online_status: number
  ai_enabled: number
  ptz_enabled: number
  status: number
}

// 告警相关
export interface Alert {
  id: number
  alert_no: string
  channel_id: number
  channel_name: string
  device_name: string
  alert_type: string
  alert_level: number
  alert_title: string
  alert_content: string
  confidence: number
  snapshot_url: string
  status: number
  alert_time: string
}

// 菜单相关
export interface Menu {
  id: number
  menu_name: string
  menu_type: number
  icon: string
  path: string
  children?: Menu[]
}
