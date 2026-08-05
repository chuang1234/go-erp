import request from './request'
import type {
  SafeUser,
  CreateUserRequest,
  UpdateUserRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 用户列表（仅管理员）
export function getUserList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<SafeUser> }>('/users', { params })
}

// 用户详情
export function getUserById(id: number) {
  return request.get<any, { data: SafeUser }>(`/users/${id}`)
}

// 创建用户
export function createUser(data: CreateUserRequest) {
  return request.post<any, { data: SafeUser }>('/users', data)
}

// 更新用户
export function updateUser(id: number, data: UpdateUserRequest) {
  return request.put<any, { data: SafeUser }>(`/users/${id}`, data)
}

// 删除用户
export function deleteUser(id: number) {
  return request.delete<any, { data: null }>(`/users/${id}`)
}
