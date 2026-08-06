import request, { downloadFile } from './request'
import type {
  Receivable,
  CreateReceivableRequest,
  UpdateReceivableRequest,
  RecordReceiptRequest,
  Payable,
  CreatePayableRequest,
  UpdatePayableRequest,
  RecordPaymentRequest,
  Receipt,
  Payment,
  FinanceSummary,
  ListQuery,
  PageResult,
} from '@/types'

// 财务汇总
export function getFinanceSummary() {
  return request.get<any, { data: FinanceSummary }>('/finance/summary')
}

// 应收账款
export function getReceivableList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Receivable> }>('/finance/receivables', { params })
}
export function createReceivable(data: CreateReceivableRequest) {
  return request.post<any, { data: Receivable }>('/finance/receivables', data)
}
export function updateReceivable(id: number, data: UpdateReceivableRequest) {
  return request.put<any, { data: Receivable }>(`/finance/receivables/${id}`, data)
}
export function deleteReceivable(id: number) {
  return request.delete<any, { data: null }>(`/finance/receivables/${id}`)
}
export function recordReceipt(id: number, data: RecordReceiptRequest) {
  return request.post<any, { data: Receipt }>(`/finance/receivables/${id}/receipt`, data)
}
export function markReceivablePaid(id: number) {
  return request.post<any, { data: Receivable }>(`/finance/receivables/${id}/mark-paid`)
}

// 应付账款
export function getPayableList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Payable> }>('/finance/payables', { params })
}
export function createPayable(data: CreatePayableRequest) {
  return request.post<any, { data: Payable }>('/finance/payables', data)
}
export function updatePayable(id: number, data: UpdatePayableRequest) {
  return request.put<any, { data: Payable }>(`/finance/payables/${id}`, data)
}
export function deletePayable(id: number) {
  return request.delete<any, { data: null }>(`/finance/payables/${id}`)
}
export function recordPayment(id: number, data: RecordPaymentRequest) {
  return request.post<any, { data: Payment }>(`/finance/payables/${id}/payment`, data)
}
export function markPayablePaid(id: number) {
  return request.post<any, { data: Payable }>(`/finance/payables/${id}/mark-paid`)
}

// 收付款记录
export function getReceiptList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Receipt> }>('/finance/receipts', { params })
}
export function getPaymentList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Payment> }>('/finance/payments', { params })
}

// 从订单 / 采购单同步生成
export function syncReceivables() {
  return request.post<any, { data: { created: number } }>('/finance/sync/receivables')
}
export function syncPayables() {
  return request.post<any, { data: { created: number } }>('/finance/sync/payables')
}

// 报表导出（CSV）
export function exportReceivables(params?: Record<string, unknown>) {
  return downloadFile('/finance/receivables/export', 'receivables.csv', params)
}
export function exportPayables(params?: Record<string, unknown>) {
  return downloadFile('/finance/payables/export', 'payables.csv', params)
}
