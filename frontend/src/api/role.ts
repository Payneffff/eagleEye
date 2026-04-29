import request from './request'
import type { Role, CreateRoleRequest, Permission, PaginatedData } from '@/types'

export function getRoleList(params?: { page?: number; page_size?: number; keyword?: string }) {
  return request.get<any, PaginatedData<Role>>('/roles', { params })
}

export function getRoleDetail(id: number) {
  return request.get<any, Role>(`/roles/${id}`)
}

export function createRole(data: CreateRoleRequest) {
  return request.post<any, Role>('/roles', data)
}

export function updateRole(id: number, data: Partial<CreateRoleRequest>) {
  return request.put<any, Role>(`/roles/${id}`, data)
}

export function deleteRole(id: number) {
  return request.delete(`/roles/${id}`)
}

export function getPermissionTree() {
  return request.get<any, Permission[]>('/permissions/tree')
}

export function assignRolePermissions(id: number, menu_ids: number[]) {
  return request.put(`/roles/${id}/permissions`, { menu_ids })
}
