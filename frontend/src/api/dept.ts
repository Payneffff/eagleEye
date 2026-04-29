import request from './request'

export interface DeptNode {
  id: number
  name: string
  parent_id: number
  leader: string
  phone: string
  sort_order: number
  children?: DeptNode[]
  user_count: number
  device_count: number
  channel_count: number
  children_count: number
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

export interface DeptCreateParams {
  name: string
  parent_id?: number
  leader?: string
  phone?: string
  sort_order?: number
}

export function getDeptTree() {
  return request.get('/depts/tree')
}

export function getDeptDetail(id: number) {
  return request.get(`/depts/${id}`)
}

export function getDeptMembers(id: number, params?: { page?: number; page_size?: number }) {
  return request.get(`/depts/${id}/members`, { params })
}

export function createDept(data: DeptCreateParams) {
  return request.post('/depts', data)
}

export function updateDept(id: number, data: Partial<DeptCreateParams>) {
  return request.put(`/depts/${id}`, data)
}

export function deleteDept(id: number) {
  return request.delete(`/depts/${id}`)
}
