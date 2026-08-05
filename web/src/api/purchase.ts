import request from './request'
import type {
  PurchaseOrder,
  CreatePurchaseOrderRequest,
  UpdatePurchaseStatusRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 采购单列表（管理员 / 经理）
export function getPurchaseList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<PurchaseOrder> }>('/purchase-orders', { params })
}

export function getPurchaseById(id: number) {
  return request.get<any, { data: PurchaseOrder }>(`/purchase-orders/${id}`)
}

export function createPurchase(data: CreatePurchaseOrderRequest) {
  return request.post<any, { data: PurchaseOrder }>('/purchase-orders', data)
}

export function confirmPurchase(id: number) {
  return request.post<any, { data: PurchaseOrder }>(`/purchase-orders/${id}/confirm`)
}

export function updatePurchaseStatus(id: number, data: UpdatePurchaseStatusRequest) {
  return request.put<any, { data: PurchaseOrder }>(`/purchase-orders/${id}/status`, data)
}

export function deletePurchase(id: number) {
  return request.delete<any, { data: null }>(`/purchase-orders/${id}`)
}
