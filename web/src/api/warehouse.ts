import request from './request'
import type {
  Warehouse,
  CreateWarehouseRequest,
  UpdateWarehouseRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 仓库列表（管理员 / 经理）
export function getWarehouseList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Warehouse> }>('/warehouses', { params })
}

export function getWarehouseById(id: number) {
  return request.get<any, { data: Warehouse }>(`/warehouses/${id}`)
}

export function createWarehouse(data: CreateWarehouseRequest) {
  return request.post<any, { data: Warehouse }>('/warehouses', data)
}

export function updateWarehouse(id: number, data: UpdateWarehouseRequest) {
  return request.put<any, { data: Warehouse }>(`/warehouses/${id}`, data)
}

export function deleteWarehouse(id: number) {
  return request.delete<any, { data: null }>(`/warehouses/${id}`)
}
