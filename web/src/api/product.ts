import request from './request'
import type {
  Product,
  ProductDetail,
  CreateProductRequest,
  UpdateProductRequest,
  CreateSkuInput,
  UpdateSkuInput,
  AddSpecInput,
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

// 商品详情（含规格维度与 SKU 列表）
export function getProductDetail(id: number) {
  return request.get<any, { data: ProductDetail }>(`/products/${id}/detail`)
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

// 为商品新增一个 SKU
export function addSku(productId: number, data: CreateSkuInput) {
  return request.post<any, { data: ProductDetail['skus'][number] }>(`/products/${productId}/skus`, data)
}

// 更新指定 SKU
export function updateSku(skuId: number, data: UpdateSkuInput) {
  return request.put<any, { data: ProductDetail['skus'][number] }>(`/products/skus/${skuId}`, data)
}

// 删除指定 SKU
export function deleteSku(skuId: number) {
  return request.delete<any, { data: null }>(`/products/skus/${skuId}`)
}

// 为商品新增一个规格维度（含取值）
export function addSpec(productId: number, data: AddSpecInput) {
  return request.post<any, { data: unknown }>(`/products/${productId}/specs`, data)
}

// 删除商品的某个规格维度（含取值）
export function deleteSpec(productId: number, specId: number) {
  return request.delete<any, { data: null }>(`/products/${productId}/specs/${specId}`)
}
