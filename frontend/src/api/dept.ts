import request from './request'

export interface DeptCreateParams {
  dept_name: string
  parent_id?: number
  leader?: string
  phone?: string
  email?: string
  sort_order?: number
  status?: number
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
