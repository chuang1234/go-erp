import { useEffect, useState, useCallback } from 'react'
import { Table, Card, Tag } from 'antd'
import { HistoryOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { getOrderHistory } from '@/api'
import type { OrderHistory, ListOrderHistoryQuery } from '@/types'
import { ORDER_OP_LABEL } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import dayjs from 'dayjs'
import './OrderHistory.less'

// 历史快照/变更明细 JSON 格式化（美化显示，失败则原样返回）
function formatHistoryJSON(s: string): string {
  if (!s) return '-'
  try {
    return JSON.stringify(JSON.parse(s), null, 2)
  } catch {
    return s
  }
}

export default function OrderHistory() {
  const { t } = useTranslation()
  const [data, setData] = useState<OrderHistory[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListOrderHistoryQuery>({ page: 1, size: 10 })

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getOrderHistory(query)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [query])

  useEffect(() => {
    loadData()
  }, [loadData])

  const opTypeOptions: SearchField['options'] = Object.entries(ORDER_OP_LABEL).map(([value, v]) => ({
    value,
    label: t(v.text),
  }))

  const fields: SearchField[] = [
    { name: 'orderNo', label: t('order.history.orderNo'), type: 'input', placeholder: t('order.history.orderNo') },
    { name: 'opType', label: t('order.history.opType'), type: 'select', options: opTypeOptions },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setQuery((prev) => ({
      ...prev,
      page: 1,
      orderNo: (values.orderNo as string) || undefined,
      opType: (values.opType as string) || undefined,
    }))
  }

  const columns: ColumnsType<OrderHistory> = [
    { title: t('order.history.orderNo'), dataIndex: 'orderNo', width: 180 },
    {
      title: t('order.history.opType'),
      dataIndex: 'opType',
      width: 120,
      render: (v: string) => {
        const l = ORDER_OP_LABEL[v]
        return <Tag color={l ? l.color : undefined}>{l ? t(l.text) : v}</Tag>
      },
    },
    { title: t('order.history.opBy'), dataIndex: 'opByName', width: 120, render: (v: string) => v || '-' },
    {
      title: t('order.history.createdAt'),
      dataIndex: 'createdAt',
      width: 180,
      render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
  ]

  return (
    <div className="order-history-page">
      <div className="page-header">
        <h2 className="page-title">
          <HistoryOutlined /> {t('order.history.title')}
        </h2>
      </div>
      <SearchForm fields={fields} onSearch={handleSearch} loading={loading} />
      <Card>
        <Table
          rowKey="id"
          columns={columns}
          dataSource={data}
          loading={loading}
          pagination={{
            current: query.page,
            pageSize: query.size,
            total,
            showSizeChanger: true,
            showTotal: (total) => t('common.totalItems', { total }),
            onChange: (p, s) => setQuery({ page: p, size: s }),
          }}
          expandable={{
            expandedRowRender: (h) => (
              <div className="order-history-detail">
                <div className="oh-field">
                  <span className="oh-label">{t('order.history.changes')}</span>
                  <pre className="oh-json">{formatHistoryJSON(h.changes)}</pre>
                </div>
                <div className="oh-field">
                  <span className="oh-label">{t('order.history.before')}</span>
                  <pre className="oh-json">{formatHistoryJSON(h.before)}</pre>
                </div>
                <div className="oh-field">
                  <span className="oh-label">{t('order.history.after')}</span>
                  <pre className="oh-json">{formatHistoryJSON(h.after)}</pre>
                </div>
                {h.remark ? (
                  <div className="oh-field">
                    <span className="oh-label">{t('order.history.remark')}</span>
                    <span>{h.remark}</span>
                  </div>
                ) : null}
              </div>
            ),
          }}
        />
      </Card>
    </div>
  )
}
