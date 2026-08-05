import type { SorterResult } from 'antd/es/table/interface'

const fieldMap: Record<string, string> = {
  id: 'id',
  createdAt: 'created_at',
  updatedAt: 'updated_at',
}

export function buildOrder<T>(
  sorter: SorterResult<T> | SorterResult<T>[] | undefined,
): string | undefined {
  const s = Array.isArray(sorter) ? sorter[0] : sorter
  if (!s || s.order == null) return undefined
  const col = fieldMap[s.field as string]
  if (!col) return undefined
  return `${col} ${s.order === 'ascend' ? 'asc' : 'desc'}`
}
