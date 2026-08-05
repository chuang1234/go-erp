import request from './request'
import type {
  InventoryView,
  InventoryHistoryView,
  CreateInventoryRequest,
  TransferInventoryRequest,
  TransferHistoryView,
  ListTransferQuery,
  ListQuery,
  PageResult,
} from '@/types'

// 入库 / 调整库存（管理员 / 经理）
export function stockIn(data: CreateInventoryRequest) {
  return request.post<any, { data: null }>('/inventories/stock-in', data)
}

// 仓库间调拨（管理员 / 经理）
export function transferInventory(data: TransferInventoryRequest) {
  return request.post<any, { data: null }>('/inventories/transfer', data)
}

// 库存列表（可按 warehouseId / productId 过滤）
export function getInventoryList(params: ListQuery & { warehouseId?: number; productId?: number }) {
  return request.get<any, { data: PageResult<InventoryView> }>('/inventories', { params })
}

// 库存流水列表（可按 warehouseId / productId 过滤）
export function getInventoryHistory(params: ListQuery & { warehouseId?: number; productId?: number }) {
  return request.get<any, { data: PageResult<InventoryHistoryView> }>('/inventories/history', { params })
}

// 调拨历史列表（可按 fromWarehouseId / toWarehouseId / productId 过滤）
export function getTransferHistory(params: ListTransferQuery) {
  return request.get<any, { data: PageResult<TransferHistoryView> }>('/inventories/transfers', { params })
}
