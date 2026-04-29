import request from './request'
import type { LoginForm, LoginResponse, UserInfo } from '@/types'

export function login(data: LoginForm): Promise<LoginResponse> {
  return request.post('/auth/login', data)
}

export function logout(): Promise<void> {
  return request.post('/auth/logout')
}

export function getCurrentUser(): Promise<UserInfo> {
  return request.get('/auth/me')
}
