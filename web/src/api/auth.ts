import request from './request'
import type {
  LoginResponse,
  RegisterRequest,
  LoginRequest,
  SafeUser,
  ChangePasswordRequest,
  UpdateProfileRequest,
  TokenResponse,
} from '@/types'

// 登录（公开）
export function login(data: LoginRequest) {
  return request.post<any, { data: LoginResponse }>('/auth/login', data)
}

// 注册租户 + 管理员（公开）
export function register(data: RegisterRequest) {
  return request.post<any, { data: LoginResponse }>('/auth/register', data)
}

// 用刷新令牌换取新令牌对（公开）
export function refreshToken(data: { refreshToken: string }) {
  return request.post<any, { data: TokenResponse }>('/auth/refresh', data)
}

// 登出（受保护，撤销全部刷新令牌）
export function logout() {
  return request.post<any, { data: null }>('/auth/logout')
}

// 获取当前用户信息（受保护）
export function getProfile() {
  return request.get<any, { data: SafeUser }>('/auth/me')
}

// 维护个人信息（受保护）
export function updateProfile(data: UpdateProfileRequest) {
  return request.put<any, { data: SafeUser }>('/auth/profile', data)
}

// 修改密码（受保护）
export function changePassword(data: ChangePasswordRequest) {
  return request.put<any, { data: null }>('/auth/password', data)
}
