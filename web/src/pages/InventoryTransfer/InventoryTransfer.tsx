import { useEffect, useState, useCallback } from 'react'
import { Card, Form, Select, InputNumber, Input, Button, message, Alert, Space, Table, Tag } from 'antd'
import { SwapOutlined, ReloadOutlined } from '@ant-design/icons'
import {
  transferInventory,
  getWarehouseList,
  getProductList,
  getInventoryList,
  getTransferHistory,
} from '@/api'
import type {
  Warehouse,
  Product,
  TransferInventoryRequest,
  TransferHistoryView,
  ListTransferQuery,
} from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { formatProductPrice } from '@/utils/productEnums'
import { buildOrder } from '@/utils/tableSort'
import type { TablePaginationConfig } from 'antd/es/table'
import './InventoryTransfer.less'

export default function InventoryTransfer() {
  const { t } = useTranslation()
  const [form] = Form.useForm<TransferInventoryRequest>()
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [products, setProducts] = useState<Product[]>([])
  const [submitting, setSubmitting] = useState(false)
  const [currentStock, setCurrentStock] = useState<number | null>(null)

  // 调拨历史
  const [history, setHistory] = useState<TransferHistoryView[]>([])
  const [historyTotal, setHistoryTotal] = useState(0)
  const [historyLoading, setHistoryLoading] = useState(false)
  const [historyQuery, setHistoryQuery] = useState<ListTransferQuery>({ page: 1, size: 10 })

  // 实时监听源仓库 / 商品，联动查询当前可用库存
  const fromWarehouseId = Form.useWatch('fromWarehouseId', form)
  const productId = Form.useWatch('productId', form)

  const loadOptions = useCallback(async () => {
    try {
      const [w, p] = await Promise.all([
        getWarehouseList({ page: 1, size: 200 }),
        getProductList({ page: 1, size: 200 }),
      ])
      setWarehouses(w.data.list || [])
      setProducts(p.data.list || [])
    } catch {
      // 拦截器已处理
    }
  }, [])

  const loadHistory = useCallback(async (q: ListTransferQuery) => {
    setHistoryLoading(true)
    try {
      const res = await getTransferHistory(q)
      setHistory(res.data.list || [])
      setHistoryTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setHistoryLoading(false)
    }
  }, [])

  useEffect(() => {
    loadOptions()
  }, [loadOptions])

  useEffect(() => {
    loadHistory(historyQuery)
  }, [loadHistory, historyQuery])

  // 源仓库 + 商品确定时，查当前可用库存，辅助用户填写数量
  useEffect(() => {
    let cancelled = false
    if (!fromWarehouseId || !productId) {
      setCurrentStock(null)
      return
    }
    setCurrentStock(null)
    getInventoryList({ page: 1, size: 1, warehouseId: fromWarehouseId, productId })
      .then((res) => {
        if (cancelled) return
        setCurrentStock(res.data.list?.[0]?.quantity ?? 0)
      })
      .catch(() => {
        if (!cancelled) setCurrentStock(null)
      })
    return () => {
      cancelled = true
    }
  }, [fromWarehouseId, productId])

  const handleSubmit = async () => {
    let v: TransferInventoryRequest
    try {
      v = await form.validateFields()
    } catch {
      return
    }
    if (v.fromWarehouseId === v.toWarehouseId) {
      message.error(t('inventory.sameWarehouseError'))
      return
    }
    try {
      setSubmitting(true)
      await transferInventory({
        fromWarehouseId: v.fromWarehouseId,
        toWarehouseId: v.toWarehouseId,
        productId: v.productId,
        quantity: v.quantity,
        remark: v.remark,
      })
      message.success(t('inventory.transferred'))
      form.resetFields()
      setCurrentStock(null)
      setHistoryQuery((q) => ({ ...q, page: 1 })) // 回到第一页查看最新调拨记录
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleReset = () => {
    form.resetFields()
    setCurrentStock(null)
  }

  const warehouseOptions = warehouses.map((w) => ({
    value: w.id,
    label: `${w.name}（${w.salesRegions || t('common.noRegion')}）`,
  }))
  const productOptions = products.map((p) => ({
    value: p.id,
    label: `${p.name}（${formatProductPrice(p.price, p.currency)}）`,
  }))

  const fields: SearchField[] = [
    { name: 'fromWarehouseId', label: t('inventory.fromWarehouse'), type: 'select', options: warehouseOptions },
    { name: 'toWarehouseId', label: t('inventory.toWarehouse'), type: 'select', options: warehouseOptions },
    { name: 'productId', label: t('common.product'), type: 'select', options: productOptions },
    { name: 'createdAt', label: t('common.createdAt'), type: 'dateRange' },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setHistoryQuery((prev) => {
      const next: ListTransferQuery = { page: 1, size: prev.size }
      if (typeof values.fromWarehouseId === 'number') next.fromWarehouseId = values.fromWarehouseId
      if (typeof values.toWarehouseId === 'number') next.toWarehouseId = values.toWarehouseId
      if (typeof values.productId === 'number') next.productId = values.productId
      if (typeof values.createdAtStart === 'string') next.createdAtStart = values.createdAtStart
      if (typeof values.createdAtEnd === 'string') next.createdAtEnd = values.createdAtEnd
      return next
    })
  }

  const columns = [
    { title: t('inventory.transferNo'), dataIndex: 'id', width: 90 },
    {
      title: t('inventory.transferRoute'),
      key: 'route',
      render: (_: unknown, r: TransferHistoryView) => (
        <span>
          <b>{r.fromWarehouseName || r.fromWarehouseId}</b>
          <span className="route-arrow"> {t('inventory.transferRouteTo')} </span>
          <b>{r.toWarehouseName || r.toWarehouseId}</b>
        </span>
      ),
    },
    {
      title: t('common.product'),
      key: 'product',
      render: (_: unknown, r: TransferHistoryView) => (
        <span>
          {r.productName}
          {r.sku ? `（${r.sku}）` : ''}
        </span>
      ),
    },
    {
      title: t('inventory.transferQuantity'),
      dataIndex: 'quantity',
      width: 100,
      align: 'right' as const,
      render: (q: number) => <Tag color="purple">{q}</Tag>,
    },
    {
      title: t('common.remark'),
      dataIndex: 'remark',
      render: (v: string) => (v ? v : <span className="muted">-</span>),
    },
    {
      title: t('inventory.transferOperator'),
      key: 'operator',
      width: 110,
      render: (_: unknown, r: TransferHistoryView) => r.operatorName || r.operatorId,
    },
    { title: t('inventory.transferTime'), dataIndex: 'createdAt', key: 'createdAt', sorter: true, width: 170 },
  ]

  return (
    <div className="inventory-transfer-page">
      <div className="page-header">
        <div>
          <h2 className="page-title">{t('inventory.transferTitle')}</h2>
          <p className="page-subtitle">{t('inventory.transferSubtitle')}</p>
        </div>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadOptions}>
            {t('common.refresh')}
          </Button>
        </Space>
      </div>

      <Card className="transfer-card">
        <Form form={form} layout="vertical" className="transfer-form">
          <Form.Item
            name="fromWarehouseId"
            label={t('inventory.fromWarehouse')}
            rules={[{ required: true, message: t('inventory.fromWarehouseRequired') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('inventory.fromWarehouse')}
              options={warehouseOptions}
            />
          </Form.Item>

          <Form.Item
            name="toWarehouseId"
            label={t('inventory.toWarehouse')}
            rules={[{ required: true, message: t('inventory.toWarehouseRequired') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('inventory.toWarehouse')}
              options={warehouseOptions}
            />
          </Form.Item>

          <Form.Item
            name="productId"
            label={t('common.product')}
            rules={[{ required: true, message: t('inventory.productRequired') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('common.product')}
              options={productOptions}
            />
          </Form.Item>

          {currentStock !== null && (
            <Alert
              type="info"
              showIcon
              className="stock-hint"
              message={`${t('inventory.currentStock')}：${currentStock}`}
            />
          )}

          <Form.Item
            name="quantity"
            label={t('inventory.transferQuantity')}
            rules={[{ required: true, message: t('inventory.quantityRequired') }]}
          >
            <InputNumber min={1} precision={0} className="full-width" />
          </Form.Item>

          <Form.Item name="remark" label={t('common.remark')}>
            <Input placeholder={t('inventory.remarkPlaceholder')} />
          </Form.Item>

          <Space>
            <Button
              type="primary"
              icon={<SwapOutlined />}
              loading={submitting}
              onClick={handleSubmit}
            >
              {t('inventory.transferConfirm')}
            </Button>
            <Button onClick={handleReset}>{t('inventory.transferReset')}</Button>
          </Space>
        </Form>
      </Card>

      <Card
        className="transfer-history-card"
        title={t('inventory.transferHistoryTitle')}
        extra={
          <Button
            icon={<ReloadOutlined />}
            onClick={() => loadHistory(historyQuery)}
          >
            {t('common.refresh')}
          </Button>
        }
      >
        <SearchForm fields={fields} onSearch={handleSearch} loading={historyLoading} />

        <Table<TransferHistoryView>
          rowKey="id"
          size="middle"
          loading={historyLoading}
          dataSource={history}
          columns={columns}
          locale={{ emptyText: t('inventory.transferHistoryEmpty') }}
          onChange={(pag: TablePaginationConfig, _filters, sorter) => {
            setHistoryQuery((prev) => ({
              ...prev,
              page: pag.current ?? 1,
              size: pag.pageSize ?? 10,
              order: buildOrder(sorter),
            }))
          }}
          pagination={{
            current: historyQuery.page,
            pageSize: historyQuery.size,
            total: historyTotal,
            showSizeChanger: true,
            showTotal: (total) => t('common.totalItems', { total }),
          }}
        />
      </Card>
    </div>
  )
}
