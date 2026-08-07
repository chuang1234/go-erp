import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Space, Modal, Form, Input, InputNumber, Select, DatePicker, message, Card, Drawer, Tag } from 'antd'
import { PlusOutlined, ReloadOutlined, HistoryOutlined } from '@ant-design/icons'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import { getInventoryList, getInventoryHistory, stockIn, getWarehouseList, getProductList, getProductDetail } from '@/api'
import type { InventoryView, InventoryHistoryView, Warehouse, Product, ProductSku, CreateInventoryRequest, ListQuery } from '@/types'
import { INV_CHANGE_LABEL } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { buildOrder } from '@/utils/tableSort'
import dayjs from 'dayjs'
import type { Dayjs } from 'dayjs'
import './Inventory.less'

const { RangePicker } = DatePicker

/** 流水抽屉的创建时间范围（起、止皆可为空） */
type DateRange = [Dayjs | null, Dayjs | null] | null

function formatSpecs(specs?: string) {
  if (!specs) return '-'
  try {
    const arr = JSON.parse(specs) as Array<{ name: string; value: string }>
    return arr.map((s) => `${s.name}:${s.value}`).join(' / ')
  } catch {
    return specs
  }
}

export default function Inventory() {
  const { t } = useTranslation()
  const [data, setData] = useState<InventoryView[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [products, setProducts] = useState<Product[]>([])
  const [skuMap, setSkuMap] = useState<Record<number, ProductSku[]>>({})

  // 入库/调整弹窗
  const [modalOpen, setModalOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()
  const selectedProductId = Form.useWatch('productId', form)

  // 流水抽屉
  const [historyOpen, setHistoryOpen] = useState(false)
  const [history, setHistory] = useState<InventoryHistoryView[]>([])
  const [historyTotal, setHistoryTotal] = useState(0)
  const [historyLoading, setHistoryLoading] = useState(false)
  const [historyQuery, setHistoryQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
  const [historyDateRange, setHistoryDateRange] = useState<DateRange>(null)

  const loadOptions = useCallback(async () => {
    try {
      const [w, p] = await Promise.all([getWarehouseList({ page: 1, size: 200 }), getProductList({ page: 1, size: 200 })])
      setWarehouses(w.data.list || [])
      setProducts(p.data.list || [])
    } catch {
      // 拦截器已处理
    }
  }, [])

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getInventoryList(query)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [query])

  useEffect(() => {
    loadOptions()
    loadData()
  }, [loadOptions, loadData])

  // 弹窗内商品切换时加载 SKU 列表并清空已选 SKU
  useEffect(() => {
    if (!selectedProductId) {
      form.setFieldsValue({ skuId: undefined })
      return
    }
    if (skuMap[selectedProductId]) {
      form.setFieldsValue({ skuId: undefined })
      return
    }
    let cancelled = false
    getProductDetail(selectedProductId)
      .then((res) => {
        if (cancelled) return
        const skus = res.data.skus || []
        setSkuMap((prev) => ({ ...prev, [selectedProductId]: skus }))
        form.setFieldsValue({ skuId: undefined })
      })
      .catch(() => {
        if (!cancelled) form.setFieldsValue({ skuId: undefined })
      })
    return () => {
      cancelled = true
    }
  }, [selectedProductId, form, skuMap])

  const fields: SearchField[] = [
    { name: 'warehouseId', label: t('common.warehouse'), type: 'select', options: warehouses.map((w) => ({ value: w.id, label: w.name })) },
    { name: 'productId', label: t('common.product'), type: 'select', options: products.map((p) => ({ value: p.id, label: p.name })) },
    { name: 'createdAt', label: t('common.createdAt'), type: 'dateRange' },
    { name: 'updatedAt', label: t('common.updatedAt'), type: 'dateRange' },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setQuery((prev) => ({ page: 1, size: prev.size, ...values }))
  }

  const openStockIn = () => {
    form.resetFields()
    form.setFieldsValue({
      changeType: 'stock_in',
      quantity: 1,
      warehouseId: query.warehouseId,
      productId: query.productId,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      const data2: CreateInventoryRequest = {
        warehouseId: v.warehouseId,
        productId: v.productId,
        skuId: v.skuId,
        quantity: v.quantity,
        changeType: v.changeType,
        remark: v.remark,
      }
      await stockIn(data2)
      message.success(v.changeType === 'adjust' ? t('inventory.adjusted') : t('inventory.stockedIn'))
      setModalOpen(false)
      loadData()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSubmitting(false)
    }
  }

  const openHistory = async (record?: InventoryView) => {
    const next: ListQuery & Record<string, unknown> = {
      page: 1,
      size: 10,
      warehouseId: record?.warehouseId,
      productId: record?.productId,
      skuId: record?.skuId,
    }
    setHistoryQuery(next)
    setHistoryDateRange(null)
    setHistoryOpen(true)
    await loadHistory(next, null)
  }

  // range 默认取当前状态；由 RangePicker 触发时显式传入新值，避免读到过期的 state。
  const loadHistory = async (q: ListQuery & Record<string, unknown>, range: DateRange = historyDateRange) => {
    setHistoryLoading(true)
    try {
      const params: ListQuery & Record<string, unknown> = { ...q }
      if (range?.[0]) params.createdAtStart = range[0].format('YYYY-MM-DD')
      if (range?.[1]) params.createdAtEnd = range[1].format('YYYY-MM-DD')
      const res = await getInventoryHistory(params)
      setHistory(res.data.list || [])
      setHistoryTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setHistoryLoading(false)
    }
  }

  const columns: ColumnsType<InventoryView> = [
    { title: t('common.warehouse'), dataIndex: 'warehouseName', width: 140 },
    { title: t('product.skuCode'), dataIndex: 'skuCode', width: 120 },
    { title: t('common.product'), dataIndex: 'productName', width: 140 },
    {
      title: t('product.specs'),
      key: 'specs',
      width: 160,
      render: (_, r) => <span className="text-muted">{formatSpecs(r.specs)}</span>,
    },
    {
      title: t('inventory.availableStock'),
      dataIndex: 'quantity',
      width: 100,
      render: (v: number) => <span style={{ color: v > 0 ? '#389e0d' : '#cf1322' }}>{v}</span>,
    },
    {
      title: t('inventory.lockedStock'),
      dataIndex: 'lockedQuantity',
      width: 100,
      render: (v: number) => (v > 0 ? <Tag color="orange">{v}</Tag> : v),
    },
    {
      title: t('inventory.onHandTotal'),
      width: 100,
      render: (_, r: InventoryView) => r.quantity + r.lockedQuantity,
    },
    {
      title: t('common.updatedAt'),
      dataIndex: 'updatedAt',
      key: 'updatedAt',
      sorter: true,
      width: 170,
      render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: t('common.actions'),
      key: 'action',
      width: 120,
      render: (_, r) => (
        <Button type="link" size="small" icon={<HistoryOutlined />} onClick={() => openHistory(r)}>
          {t('inventory.history')}
        </Button>
      ),
    },
  ]

  const skuOptionsFor = (productId?: number) => {
    if (!productId) return []
    return (skuMap[productId] || []).map((sku) => ({
      value: sku.id,
      label: `${sku.skuCode}${sku.specSnapshot ? `（${formatSpecs(sku.specSnapshot)}）` : ''}`,
    }))
  }

  return (
    <div className="inventory-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.inventories')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openStockIn}>
            {t('inventory.stockInAdjust')}
          </Button>
        </Space>
      </div>
      <Card>
        <SearchForm fields={fields} onSearch={handleSearch} loading={loading} />
        <Table
          rowKey={(r) => `${r.warehouseId}-${r.skuId}`}
          columns={columns}
          dataSource={data}
          loading={loading}
          onChange={(pag: TablePaginationConfig, _filters, sorter) => {
            setQuery((prev) => ({
              ...prev,
              page: pag.current ?? 1,
              size: pag.pageSize ?? 10,
              order: buildOrder(sorter),
            }))
          }}
          pagination={{
            current: query.page,
            pageSize: query.size,
            total,
            showSizeChanger: true,
            showTotal: (total) => t('common.totalItems', { total }),
          }}
        />
      </Card>

      <Modal
        maskClosable={false}
        title={t('inventory.stockInAdjustTitle')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <Form.Item name="changeType" label={t('inventory.operationType')} rules={[{ required: true }]}>
            <Select>
              <Select.Option value="stock_in">{t('inventory.stockIn')}</Select.Option>
              <Select.Option value="adjust">{t('inventory.adjust')}</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="warehouseId" label={t('common.warehouse')} rules={[{ required: true, message: t('inventory.warehouseRequired') }]}>
            <Select
              showSearch
              optionFilterProp="label"
              options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || t('common.noRegion')}）` }))}
            />
          </Form.Item>
          <Form.Item name="productId" label={t('common.product')} rules={[{ required: true, message: t('inventory.productRequired') }]}>
            <Select
              showSearch
              optionFilterProp="label"
              options={products.map((p) => ({ value: p.id, label: p.name }))}
            />
          </Form.Item>
          <Form.Item
            name="skuId"
            label={t('inventory.selectSku')}
            rules={[{ required: true, message: t('inventory.skuRequired') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              disabled={!selectedProductId}
              placeholder={selectedProductId ? t('inventory.selectSku') : t('inventory.productRequired')}
              options={skuOptionsFor(selectedProductId)}
            />
          </Form.Item>
          <Form.Item
            name="quantity"
            label={t('inventory.quantity')}
            rules={[{ required: true, message: t('inventory.quantityRequired') }]}
            tooltip={t('inventory.quantityTooltip')}
          >
            <InputNumber min={-1000000} precision={0} className="full-width" />
          </Form.Item>
          <Form.Item name="remark" label={t('common.remark')}>
            <Input placeholder={t('inventory.remarkPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer maskClosable={false} title={t('inventory.historyTitle')} width={820} open={historyOpen} onClose={() => setHistoryOpen(false)}>
        <Space className="inventory-filters" wrap>
          <Select
            allowClear
            placeholder={t('inventory.filterByWarehouse')}
            style={{ width: 160 }}
            value={historyQuery.warehouseId}
            onChange={(v) => {
              const next = { ...historyQuery, warehouseId: v, page: 1 }
              setHistoryQuery(next)
              loadHistory(next)
            }}
            options={warehouses.map((w) => ({ value: w.id, label: w.name }))}
          />
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            placeholder={t('inventory.filterByProduct')}
            style={{ width: 160 }}
            value={historyQuery.productId}
            onChange={(v) => {
              const next = { ...historyQuery, productId: v, skuId: undefined, page: 1 }
              setHistoryQuery(next)
              loadHistory(next)
            }}
            options={products.map((p) => ({ value: p.id, label: p.name }))}
          />
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            placeholder={t('inventory.filterBySku')}
            style={{ width: 180 }}
            value={historyQuery.skuId}
            onChange={(v) => {
              const next = { ...historyQuery, skuId: v, page: 1 }
              setHistoryQuery(next)
              loadHistory(next)
            }}
            options={skuOptionsFor(historyQuery.productId as number | undefined)}
          />
          <RangePicker
            value={historyDateRange}
            onChange={(v) => {
              const range = (v as DateRange) ?? null
              setHistoryDateRange(range)
              const next = { ...historyQuery, page: 1 }
              setHistoryQuery(next)
              loadHistory(next, range)
            }}
          />
        </Space>
        <Table
          rowKey="id"
          size="small"
          loading={historyLoading}
          columns={[
            {
              title: t('inventory.type'),
              dataIndex: 'changeType',
              width: 80,
              render: (t2: string) => {
                const l = INV_CHANGE_LABEL[t2]
                return <Tag color={l?.color}>{t(l?.text || t2)}</Tag>
              },
            },
            { title: t('common.warehouse'), dataIndex: 'warehouseName', width: 110 },
            { title: t('product.skuCode'), dataIndex: 'skuCode', width: 120 },
            { title: t('common.product'), dataIndex: 'productName', width: 110 },
            {
              title: t('product.specs'),
              key: 'specs',
              width: 140,
              render: (_, r) => <span className="text-muted">{formatSpecs(r.specs)}</span>,
            },
            {
              title: t('inventory.change'),
              dataIndex: 'changeQty',
              width: 80,
              render: (v: number) => <span style={{ color: v >= 0 ? '#cf1322' : '#389e0d' }}>{v >= 0 ? `+${v}` : v}</span>,
            },
            { title: t('inventory.before'), dataIndex: 'beforeQty', width: 80 },
            { title: t('inventory.after'), dataIndex: 'afterQty', width: 80 },
            { title: t('inventory.lockedBefore'), dataIndex: 'beforeLocked', width: 80 },
            { title: t('inventory.lockedAfter'), dataIndex: 'afterLocked', width: 80 },
            { title: t('common.remark'), dataIndex: 'remark', width: 120 },
            {
              title: t('common.time'),
              dataIndex: 'createdAt',
              width: 160,
              render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
            },
          ]}
          dataSource={history}
          pagination={{
            current: historyQuery.page,
            pageSize: historyQuery.size,
            total: historyTotal,
            showTotal: (total) => t('common.totalItems', { total }),
            onChange: (p, s) => {
              const next = { ...historyQuery, page: p, size: s }
              setHistoryQuery(next)
              loadHistory(next)
            },
          }}
        />
      </Drawer>
    </div>
  )
}
