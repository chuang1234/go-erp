import request from './request'
import type {
  Supplier,
  CreateSupplierRequest,
  UpdateSupplierRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 供应商列表（管理员 / 经理）
export function getSupplierList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Supplier> }>('/suppliers', { params })
}

export function getSupplierById(id: number) {
  return request.get<any, { data: Supplier }>(`/suppliers/${id}`)
}

export function createSupplier(data: CreateSupplierRequest) {
  return request.post<any, { data: Supplier }>('/suppliers', data)
}

export function updateSupplier(id: number, data: UpdateSupplierRequest) {
  return request.put<any, { data: Supplier }>(`/suppliers/${id}`, data)
}

export function deleteSupplier(id: number) {
  return request.delete<any, { data: null }>(`/suppliers/${id}`)
}
