import request from './request'
import type {
  Customer,
  CreateCustomerRequest,
  UpdateCustomerRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 客户列表（管理员 / 经理）
export function getCustomerList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Customer> }>('/customers', { params })
}

export function getCustomerById(id: number) {
  return request.get<any, { data: Customer }>(`/customers/${id}`)
}

export function createCustomer(data: CreateCustomerRequest) {
  return request.post<any, { data: Customer }>('/customers', data)
}

export function updateCustomer(id: number, data: UpdateCustomerRequest) {
  return request.put<any, { data: Customer }>(`/customers/${id}`, data)
}

export function deleteCustomer(id: number) {
  return request.delete<any, { data: null }>(`/customers/${id}`)
}
