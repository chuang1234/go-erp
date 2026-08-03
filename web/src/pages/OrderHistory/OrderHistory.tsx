import { useEffect, useState, useCallback } from 'react'
import { Table, Card, Select, Input, Space, Tag, Button } from 'antd'
import { HistoryOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { getOrderHistory } from '@/api'
import type { OrderHistory, ListOrderHistoryQuery } from '@/types'
import { ORDER_OP_LABEL } from '@/types'
import { useTranslation } from '@/i18n'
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
  const [opType, setOpType] = useState<string>('')
  const [orderNo, setOrderNo] = useState<string>('')
  const [orderNoInput, setOrderNoInput] = useState<string>('')

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const params: ListOrderHistoryQuery = { ...query }
      if (opType) params.opType = opType
      if (orderNo) params.orderNo = orderNo
      const res = await getOrderHistory(params)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [query, opType, orderNo])

  useEffect(() => {
    loadData()
  }, [loadData])

  const handleSearch = () => {
    setQuery((q) => ({ ...q, page: 1 }))
    setOrderNo(orderNoInput)
  }

  const handleReset = () => {
    setOpType('')
    setOrderNo('')
    setOrderNoInput('')
    setQuery({ page: 1, size: 10 })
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
        <Space wrap>
          <Input
            allowClear
            placeholder={t('order.history.orderNo')}
            value={orderNoInput}
            onChange={(e) => setOrderNoInput(e.target.value)}
            onPressEnter={handleSearch}
            style={{ width: 180 }}
          />
          <Select
            allowClear
            placeholder={t('order.history.filterAll')}
            value={opType || undefined}
            onChange={(v) => {
              setOpType(v || '')
              setQuery((q) => ({ ...q, page: 1 }))
            }}
            style={{ width: 150 }}
            options={Object.entries(ORDER_OP_LABEL).map(([k, v]) => ({ value: k, label: t(v.text) }))}
          />
          <Space>
            <Button type="primary" onClick={handleSearch}>
              {t('common.search')}
            </Button>
            <Button onClick={handleReset}>{t('common.reset')}</Button>
          </Space>
        </Space>
      </div>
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
