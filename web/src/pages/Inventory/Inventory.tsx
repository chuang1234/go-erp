import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Space, Modal, Form, Input, InputNumber, Select, message, Card, Drawer, Tag } from 'antd'
import { PlusOutlined, ReloadOutlined, HistoryOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { getInventoryList, getInventoryHistory, stockIn, getWarehouseList, getProductList } from '@/api'
import type { InventoryView, InventoryHistoryView, Warehouse, Product, CreateInventoryRequest, ListQuery } from '@/types'
import { INV_CHANGE_LABEL } from '@/types'
import { useTranslation } from '@/i18n'
import { formatProductPrice } from '@/utils/productEnums'
import dayjs from 'dayjs'
import './Inventory.less'

export default function Inventory() {
  const { t } = useTranslation()
  const [data, setData] = useState<InventoryView[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & { warehouseId?: number; productId?: number }>({ page: 1, size: 10 })
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [products, setProducts] = useState<Product[]>([])

  // 入库/调整弹窗
  const [modalOpen, setModalOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()

  // 流水抽屉
  const [historyOpen, setHistoryOpen] = useState(false)
  const [history, setHistory] = useState<InventoryHistoryView[]>([])
  const [historyTotal, setHistoryTotal] = useState(0)
  const [historyLoading, setHistoryLoading] = useState(false)
  const [historyQuery, setHistoryQuery] = useState<ListQuery & { warehouseId?: number; productId?: number }>({ page: 1, size: 10 })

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
    const next: ListQuery & { warehouseId?: number; productId?: number } = {
      page: 1,
      size: 10,
      warehouseId: record?.warehouseId,
      productId: record?.productId,
    }
    setHistoryQuery(next)
    setHistoryOpen(true)
    await loadHistory(next)
  }

  const loadHistory = async (q: ListQuery & { warehouseId?: number; productId?: number }) => {
    setHistoryLoading(true)
    try {
      const res = await getInventoryHistory(q)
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
    { title: t('product.sku'), dataIndex: 'sku', width: 120 },
    { title: t('common.product'), dataIndex: 'productName', width: 160 },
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
        <Space className="inventory-filters" wrap>
          <Select
            allowClear
            placeholder={t('inventory.filterByWarehouse')}
            style={{ width: 180 }}
            value={query.warehouseId}
            onChange={(v) => setQuery({ ...query, warehouseId: v, page: 1 })}
            options={warehouses.map((w) => ({ value: w.id, label: w.name }))}
          />
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            placeholder={t('inventory.filterByProduct')}
            style={{ width: 200 }}
            value={query.productId}
            onChange={(v) => setQuery({ ...query, productId: v, page: 1 })}
            options={products.map((p) => ({ value: p.id, label: `${p.name}` }))}
          />
        </Space>
        <Table
          rowKey={(r) => `${r.warehouseId}-${r.productId}`}
          columns={columns}
          dataSource={data}
          loading={loading}
          pagination={{
            current: query.page,
            pageSize: query.size,
            total,
            showSizeChanger: true,
            showTotal: (total) => t('common.totalItems', { total }),
            onChange: (p, s) => setQuery({ ...query, page: p, size: s }),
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
              options={products.map((p) => ({ value: p.id, label: `${p.name}（${formatProductPrice(p.price, p.currency)}）` }))}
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

      <Drawer maskClosable={false} title={t('inventory.historyTitle')} width={760} open={historyOpen} onClose={() => setHistoryOpen(false)}>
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
            style={{ width: 180 }}
            value={historyQuery.productId}
            onChange={(v) => {
              const next = { ...historyQuery, productId: v, page: 1 }
              setHistoryQuery(next)
              loadHistory(next)
            }}
            options={products.map((p) => ({ value: p.id, label: p.name }))}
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
            { title: t('common.product'), dataIndex: 'productName', width: 120 },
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
