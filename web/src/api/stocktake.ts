import request, { downloadFile } from './request'
import type {
  Stocktake,
  StocktakeItem,
  StocktakeDetail,
  StocktakeSummary,
  CreateStocktakeRequest,
  AddStocktakeItemRequest,
  RecordStocktakeItemRequest,
  BatchRecordStocktakeRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 盘点单列表
export function getStocktakeList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Stocktake> }>('/stocktakes', { params })
}

// 盘点概览
export function getStocktakeSummary() {
  return request.get<any, { data: StocktakeSummary }>('/stocktakes/summary')
}

// 盘点单详情（含明细）
export function getStocktake(id: number) {
  return request.get<any, { data: StocktakeDetail }>(`/stocktakes/${id}`)
}

// 创建盘点单（自动生成账面快照明细）
export function createStocktake(data: CreateStocktakeRequest) {
  return request.post<any, { data: StocktakeDetail }>('/stocktakes', data)
}

// 删除盘点单
export function deleteStocktake(id: number) {
  return request.delete<any, { data: null }>(`/stocktakes/${id}`)
}

// 明细列表（分页/过滤）
export function getStocktakeItems(id: number, params?: Record<string, unknown>) {
  return request.get<any, { data: PageResult<StocktakeItem> }>(`/stocktakes/${id}/items`, { params })
}

// 手动补一条明细
export function addStocktakeItem(id: number, data: AddStocktakeItemRequest) {
  return request.post<any, { data: StocktakeItem }>(`/stocktakes/${id}/items`, data)
}

// 录入单条实盘数
export function recordStocktakeItem(id: number, itemId: number, data: RecordStocktakeItemRequest) {
  return request.put<any, { data: StocktakeItem }>(`/stocktakes/${id}/items/${itemId}`, data)
}

// 批量录入实盘数
export function batchRecordStocktake(id: number, data: BatchRecordStocktakeRequest) {
  return request.put<any, { data: null }>(`/stocktakes/${id}/items`, data)
}

// 完成盘点（按差异校正库存）
export function completeStocktake(id: number) {
  return request.post<any, { data: StocktakeDetail }>(`/stocktakes/${id}/complete`)
}

// 取消盘点
export function cancelStocktake(id: number) {
  return request.post<any, { data: Stocktake }>(`/stocktakes/${id}/cancel`)
}

// 导出盘点差异表（CSV）
export function exportStocktake(id: number, code?: string) {
  return downloadFile(`/stocktakes/${id}/export`, `stocktake_${code || id}.csv`)
}
