import request from './request'
import type { CreateUserRequest, UpdateUserRequest } from '@/types'

export interface UserListParams {
  keyword?: string
  dept_id?: number
  status?: number
  page?: number
  page_size?: number
}

export function getUserList(params: UserListParams) {
  return request.get('/users', { params })
}

export function getUserDetail(id: number) {
  return request.get(`/users/${id}`)
}

export function createUser(data: CreateUserRequest) {
  return request.post('/users', data)
}

export function updateUser(id: number, data: UpdateUserRequest) {
  return request.put(`/users/${id}`, data)
}

export function deleteUser(id: number) {
  return request.delete(`/users/${id}`)
}

export function resetPassword(id: number) {
  return request.post(`/users/${id}/reset-password`)
}
