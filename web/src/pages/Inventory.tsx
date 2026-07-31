import { useEffect, useState, useCallback } from 'react'
import {
  Table,
  Button,
  Space,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  message,
  Card,
  Drawer,
  Tag,
} from 'antd'
import { PlusOutlined, ReloadOutlined, HistoryOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import {
  getInventoryList,
  getInventoryHistory,
  stockIn,
  getWarehouseList,
  getProductList,
} from '@/api'
import type {
  InventoryView,
  InventoryHistoryView,
  Warehouse,
  Product,
  CreateInventoryRequest,
  ListQuery,
} from '@/types'
import { INV_CHANGE_LABEL } from '@/types'
import dayjs from 'dayjs'

export default function Inventory() {
  const [data, setData] = useState<InventoryView[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & { warehouseId?: number; productId?: number }>({
    page: 1,
    size: 10,
  })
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
  const [historyQuery, setHistoryQuery] = useState<ListQuery & { warehouseId?: number; productId?: number }>({
    page: 1,
    size: 10,
  })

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
      message.success(v.changeType === 'adjust' ? '调整成功' : '入库成功')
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
    { title: '仓库', dataIndex: 'warehouseName', width: 140 },
    { title: 'SKU', dataIndex: 'sku', width: 120 },
    { title: '商品', dataIndex: 'productName', width: 160 },
    {
      title: '可用库存',
      dataIndex: 'quantity',
      width: 100,
      render: (v: number) => <span style={{ color: v > 0 ? '#389e0d' : '#cf1322' }}>{v}</span>,
    },
    { title: '锁定库存', dataIndex: 'lockedQuantity', width: 100, render: (v: number) => (v > 0 ? <Tag color="orange">{v}</Tag> : v) },
    {
      title: '在库总量',
      width: 100,
      render: (_, r: InventoryView) => (r.quantity + r.lockedQuantity),
    },
    {
      title: '更新时间',
      dataIndex: 'updatedAt',
      width: 170,
      render: (t: string) => (t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 120,
      render: (_, r) => (
        <Button type="link" size="small" icon={<HistoryOutlined />} onClick={() => openHistory(r)}>
          流水
        </Button>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>库存管理</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openStockIn}>
            入库 / 调整
          </Button>
        </Space>
      </div>
      <Card>
        <Space style={{ marginBottom: 12 }} wrap>
          <Select
            allowClear
            placeholder="按仓库筛选"
            style={{ width: 180 }}
            value={query.warehouseId}
            onChange={(v) => setQuery({ ...query, warehouseId: v, page: 1 })}
            options={warehouses.map((w) => ({ value: w.id, label: w.name }))}
          />
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            placeholder="按商品筛选"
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
            showTotal: (t) => `共 ${t} 条`,
            onChange: (p, s) => setQuery({ ...query, page: p, size: s }),
          }}
        />
      </Card>

      <Modal
        title="入库 / 调整库存"
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="changeType" label="操作类型" rules={[{ required: true }]}>
            <Select>
              <Select.Option value="stock_in">入库（增加）</Select.Option>
              <Select.Option value="adjust">调整（可正可负）</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="warehouseId" label="仓库" rules={[{ required: true, message: '请选择仓库' }]}>
            <Select
              showSearch
              optionFilterProp="label"
              options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || '不限区域'}）` }))}
            />
          </Form.Item>
          <Form.Item name="productId" label="商品" rules={[{ required: true, message: '请选择商品' }]}>
            <Select
              showSearch
              optionFilterProp="label"
              options={products.map((p) => ({ value: p.id, label: `${p.name}（¥${p.price.toFixed(2)}）` }))}
            />
          </Form.Item>
          <Form.Item name="quantity" label="变动数量" rules={[{ required: true, message: '请输入数量' }]} tooltip="正数为增加，调整模式可填负数">
            <InputNumber min={-1000000} precision={0} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input placeholder="选填，如：采购入库 / 盘盈" />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        title="库存变动流水"
        width={760}
        open={historyOpen}
        onClose={() => setHistoryOpen(false)}
      >
        <Space style={{ marginBottom: 12 }} wrap>
          <Select
            allowClear
            placeholder="按仓库筛选"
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
            placeholder="按商品筛选"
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
              title: '类型',
              dataIndex: 'changeType',
              width: 80,
              render: (t: string) => {
                const l = INV_CHANGE_LABEL[t]
                return <Tag color={l?.color}>{l?.text || t}</Tag>
              },
            },
            { title: '仓库', dataIndex: 'warehouseName', width: 110 },
            { title: '商品', dataIndex: 'productName', width: 120 },
            {
              title: '变动',
              dataIndex: 'changeQty',
              width: 80,
              render: (v: number) => (
                <span style={{ color: v >= 0 ? '#cf1322' : '#389e0d' }}>
                  {v >= 0 ? `+${v}` : v}
                </span>
              ),
            },
            { title: '变动前', dataIndex: 'beforeQty', width: 80 },
            { title: '变动后', dataIndex: 'afterQty', width: 80 },
            { title: '锁定前', dataIndex: 'beforeLocked', width: 80 },
            { title: '锁定后', dataIndex: 'afterLocked', width: 80 },
            { title: '备注', dataIndex: 'remark', width: 120 },
            {
              title: '时间',
              dataIndex: 'createdAt',
              width: 160,
              render: (t: string) => (t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '-'),
            },
          ]}
          dataSource={history}
          pagination={{
            current: historyQuery.page,
            pageSize: historyQuery.size,
            total: historyTotal,
            showTotal: (t) => `共 ${t} 条`,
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
