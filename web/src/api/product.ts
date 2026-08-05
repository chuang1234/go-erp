import request from './request'
import type {
  Product,
  CreateProductRequest,
  UpdateProductRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 商品列表（管理员 / 经理）
export function getProductList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Product> }>('/products', { params })
}

export function getProductById(id: number) {
  return request.get<any, { data: Product }>(`/products/${id}`)
}

export function createProduct(data: CreateProductRequest) {
  return request.post<any, { data: Product }>('/products', data)
}

export function updateProduct(id: number, data: UpdateProductRequest) {
  return request.put<any, { data: Product }>(`/products/${id}`, data)
}

export function deleteProduct(id: number) {
  return request.delete<any, { data: null }>(`/products/${id}`)
}
