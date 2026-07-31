import request from './request'
import type { DashboardStats } from '@/types'

// 仪表盘真实经营指标（任意登录用户可见）
export function getDashboard() {
  return request.get<any, { data: DashboardStats }>('/dashboard')
}
