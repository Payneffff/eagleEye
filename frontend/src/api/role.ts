import request from './request'

export interface Role {
  id: number
  role_name: string
  role_key: string
  status: number
  remark: string
  created_at: string
}

interface RoleResponse {
  list: Role[]
  total: number
  page: number
  page_size: number
}

interface CreateRoleData {
  role_name: string
  role_key: string
  status?: number
  remark?: string
}

// 获取角色列表
export function getRoleList(params?: { page?: number; page_size?: number; keyword?: string }) {
  return request.get<any, RoleResponse>('/roles', { params })
}

// 获取角色详情
export function getRoleDetail(id: number) {
  return request.get<any, Role>(`/roles/${id}`)
}

// 创建角色
export function createRole(data: CreateRoleData) {
  return request.post<any, Role>('/roles', data)
}

// 更新角色
export function updateRole(id: number, data: Partial<CreateRoleData>) {
  return request.put<any, Role>(`/roles/${id}`, data)
}

// 删除角色
export function deleteRole(id: number) {
  return request.delete(`/roles/${id}`)
}

// 获取权限树
export function getPermissionTree() {
  return request.get<any, any>('/permissions/tree')
}
