import request from './request'
import type {
  Category,
  CreateCategoryRequest,
  UpdateCategoryRequest,
  ListQuery,
  PageResult,
} from '@/types'

// 商品目录列表（管理员 / 经理）
export function getCategoryList(params: ListQuery & Record<string, unknown>) {
  return request.get<any, { data: PageResult<Category> }>('/categories', { params })
}

export function getCategoryById(id: number) {
  return request.get<any, { data: Category }>(`/categories/${id}`)
}

export function createCategory(data: CreateCategoryRequest) {
  return request.post<any, { data: Category }>('/categories', data)
}

export function updateCategory(id: number, data: UpdateCategoryRequest) {
  return request.put<any, { data: Category }>(`/categories/${id}`, data)
}

export function deleteCategory(id: number) {
  return request.delete<any, { data: null }>(`/categories/${id}`)
}
