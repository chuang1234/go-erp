import request from './request'
import type {
  Order,
  CreateOrderRequest,
  UpdateOrderStatusRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 订单列表（管理员 / 经理 / 员工）
export function getOrderList(params: ListQuery) {
  return request.get<any, { data: PageResult<Order> }>('/orders', { params })
}

export function getOrderById(id: number) {
  return request.get<any, { data: Order }>(`/orders/${id}`)
}

export function createOrder(data: CreateOrderRequest) {
  return request.post<any, { data: Order }>('/orders', data)
}

export function updateOrderStatus(id: number, data: UpdateOrderStatusRequest) {
  return request.put<any, { data: Order }>(`/orders/${id}/status`, data)
}

export function deleteOrder(id: number) {
  return request.delete<any, { data: null }>(`/orders/${id}`)
}
