import request from './request'
import type { LoginRequest, LoginResponse, UserInfo, ChangePasswordRequest } from '@/types'

export function login(data: LoginRequest): Promise<LoginResponse> {
  return request.post('/auth/login', data)
}

export function logout(): Promise<void> {
  return request.post('/auth/logout')
}

export function getCurrentUser(): Promise<UserInfo> {
  return request.get('/auth/me')
}

export function refreshToken(refresh_token: string): Promise<LoginResponse> {
  return request.post('/auth/refresh', { refresh_token })
}

export function changePassword(data: ChangePasswordRequest): Promise<void> {
  return request.put('/auth/password', data)
}
