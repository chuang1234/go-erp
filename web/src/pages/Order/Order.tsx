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
  Popconfirm,
  Tag,
  Card,
  Drawer,
  Descriptions,
  Divider,
} from 'antd'
import { PlusOutlined, ReloadOutlined, DeleteOutlined, EyeOutlined, HistoryOutlined } from '@ant-design/icons'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import {
  getOrderList,
  createOrder,
  updateOrderStatus,
  deleteOrder,
  getOrderById,
  getProductList,
  getWarehouseList,
  getCustomerList,
  getOrderHistory,
} from '@/api'
import type { Order, Product, Warehouse, Customer, CreateOrderRequest, OrderItemInput, ListQuery, OrderHistory } from '@/types'
import { SALES_REGIONS, ORDER_OP_LABEL } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { formatProductPrice } from '@/utils/productEnums'
import { buildOrder } from '@/utils/tableSort'
import dayjs from 'dayjs'
import './Order.less'

// 历史快照/变更明细 JSON 格式化（美化显示，失败则原样返回）
function formatHistoryJSON(s: string): string {
  if (!s) return '-'
  try {
    return JSON.stringify(JSON.parse(s), null, 2)
  } catch {
    return s
  }
}

const STATUS_LABEL: Record<string, string> = {
  pending: 'order.statusPending',
  paid: 'order.statusPaid',
  shipped: 'order.statusShipped',
  completed: 'order.statusCompleted',
  cancelled: 'order.statusCancelled',
  returned: 'order.statusReturned',
}

// 状态对应的标签颜色（与中文文案一一对应，避免重复书写）
const STATUS_COLOR: Record<string, string> = {
  pending: 'orange',
  paid: 'blue',
  shipped: 'cyan',
  completed: 'green',
  cancelled: 'red',
  returned: 'magenta',
}

// 状态机：每个状态允许触发的下一步动作（与后端 CanTransitionOrder 保持一致）
const NEXT_ACTIONS: Record<string, { to: string; label: string; danger?: boolean }[]> = {
  pending: [
    { to: 'paid', label: 'order.actionConfirm' },
    { to: 'cancelled', label: 'order.actionCancel', danger: true },
  ],
  paid: [
    { to: 'shipped', label: 'order.actionShip' },
    { to: 'cancelled', label: 'order.actionCancel', danger: true },
  ],
  shipped: [
    { to: 'completed', label: 'order.actionComplete' },
    { to: 'returned', label: 'order.actionReturn', danger: true },
  ],
  completed: [{ to: 'returned', label: 'order.actionReturn', danger: true }],
  returned: [],
  cancelled: [],
}

export default function Order() {
  const { t } = useTranslation()
  const [data, setData] = useState<Order[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [products, setProducts] = useState<Product[]>([])
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [customers, setCustomers] = useState<Customer[]>([])
  const [detail, setDetail] = useState<Order | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [history, setHistory] = useState<OrderHistory[]>([])
  const [historyLoading, setHistoryLoading] = useState(false)
  const [historyOpen, setHistoryOpen] = useState(false)
  const [historyOrderNo, setHistoryOrderNo] = useState('')
  const [form] = Form.useForm()

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getOrderList(query)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [query])

  // 选项数据（仓库/商品/客户）用于表格列与详情展示，必须在初始化时加载，
  // 否则首屏仓库列会显示成 `-<id>-` 而非真实名称。
  const loadOptions = useCallback(async () => {
    try {
      const [pres, wres, cres] = await Promise.all([
        getProductList({ page: 1, size: 200 }),
        getWarehouseList({ page: 1, size: 200 }),
        getCustomerList({ page: 1, size: 200 }),
      ])
      setProducts(pres.data.list || [])
      setWarehouses(wres.data.list || [])
      setCustomers(cres.data.list || [])
    } catch {
      // 拦截器已处理
    }
  }, [])

  useEffect(() => {
    loadData()
  }, [loadData])

  useEffect(() => {
    loadOptions()
  }, [loadOptions])

  const statusOptions: SearchField['options'] = Object.entries(STATUS_LABEL).map(([value, key]) => ({
    value,
    label: t(key),
  }))

  const fields: SearchField[] = [
    { name: 'orderNo', label: t('order.orderNo'), type: 'input', placeholder: t('order.orderNo') },
    { name: 'customerName', label: t('order.customer'), type: 'input', placeholder: t('order.customer') },
    { name: 'status', label: t('common.status'), type: 'select', options: statusOptions },
    { name: 'createdAt', label: t('common.createdAt'), type: 'dateRange' },
    {
      name: 'warehouseId',
      label: t('common.warehouse'),
      type: 'select',
      options: warehouses.map((w) => ({ value: w.id, label: w.name })),
    },
    {
      name: 'region',
      label: t('common.salesRegion'),
      type: 'select',
      options: SALES_REGIONS.map((r) => ({ label: r, value: r })),
    },
    {
      name: 'customerId',
      label: t('order.customer'),
      type: 'select',
      options: customers.map((c) => ({ value: c.id, label: c.name })),
    },
    { name: 'updatedAt', label: t('common.updatedAt'), type: 'dateRange' },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setQuery((prev) => ({ page: 1, size: prev.size, ...values }))
  }

  const openCreate = async () => {
    await loadOptions()
    form.resetFields()
    form.setFieldsValue({ items: [{ productId: undefined, quantity: 1 }] })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      const items: OrderItemInput[] = (v.items || []).map((it: { productId: number; quantity: number }) => ({
        productId: it.productId,
        quantity: it.quantity,
      }))
      const data2: CreateOrderRequest = {
        warehouseId: v.warehouseId,
        region: v.region,
        customerId: v.customerId,
        remark: v.remark,
        items,
      }
      await createOrder(data2)
      message.success(t('order.created'))
      setModalOpen(false)
      loadData()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSubmitting(false)
    }
  }

  const openDetail = async (id: number) => {
    try {
      const res = await getOrderById(id)
      setDetail(res.data)
      setDetailOpen(true)
    } catch {
      // 拦截器已处理
    }
  }

  const openHistory = async (order: Order) => {
    setHistoryOrderNo(order.orderNo)
    setHistoryOpen(true)
    setHistoryLoading(true)
    try {
      const res = await getOrderHistory({ orderId: order.id, page: 1, size: 20 })
      setHistory(res.data.list || [])
    } catch {
      // 拦截器已处理
    } finally {
      setHistoryLoading(false)
    }
  }

  const changeStatus = async (order: Order, status: string) => {
    try {
      await updateOrderStatus(order.id, { status })
      message.success(t('order.statusUpdated'))
      loadData()
      if (detail && detail.id === order.id) {
        setDetail({ ...detail, status })
      }
    } catch {
      // 拦截器已处理
    }
  }

  const handleDelete = async (id: number) => {
    try {
      await deleteOrder(id)
      message.success(t('common.deleted'))
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Order> = [
    { title: t('order.orderNo'), dataIndex: 'orderNo', width: 180 },
    { title: t('order.customer'), dataIndex: 'customerName', width: 120 },
    {
      title: t('common.warehouse'),
      dataIndex: 'warehouseId',
      width: 120,
      render: (id: number) => warehouses.find((w) => w.id === id)?.name || `-${id}-`,
    },
    {
      title: t('common.salesRegion'),
      dataIndex: 'region',
      width: 90,
      render: (v: string) => (v ? <Tag color="blue">{v}</Tag> : '-'),
    },
    {
      title: t('common.status'),
      dataIndex: 'status',
      width: 100,
      render: (s: string) => {
        const l = STATUS_LABEL[s]
        return <Tag color={l ? STATUS_COLOR[s] : undefined}>{l ? t(l) : s}</Tag>
      },
    },
    { title: t('common.amount'), dataIndex: 'totalAmount', width: 110, render: (v: number) => `¥${v.toFixed(2)}` },
    {
      title: t('common.createdAt'),
      dataIndex: 'createdAt',
      key: 'createdAt',
      sorter: true,
      width: 170,
      render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: t('common.actions'),
      key: 'action',
      width: 260,
      render: (_, r) => {
        const actions = NEXT_ACTIONS[r.status] || []
        return (
          <Space size="small" wrap>
            <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => openDetail(r.id)}>
              {t('common.detail')}
            </Button>
            <Button type="link" size="small" icon={<HistoryOutlined />} onClick={() => openHistory(r)}>
              {t('order.history.viewHistory')}
            </Button>
            {actions.map((a) =>
              a.danger ? (
                <Popconfirm
                  key={a.to}
                  title={t('order.confirmAction', { action: t(a.label) })}
                  onConfirm={() => changeStatus(r, a.to)}
                >
                  <Button type="link" size="small" danger>
                    {t(a.label)}
                  </Button>
                </Popconfirm>
              ) : (
                <Button key={a.to} type="link" size="small" onClick={() => changeStatus(r, a.to)}>
                  {t(a.label)}
                </Button>
              ),
            )}
            <Popconfirm title={t('common.confirmDelete')} onConfirm={() => handleDelete(r.id)}>
              <Button type="link" size="small" danger icon={<DeleteOutlined />}>
                {t('common.delete')}
              </Button>
            </Popconfirm>
          </Space>
        )
      },
    },
  ]

  return (
    <div className="order-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.orders')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            {t('order.add')}
          </Button>
        </Space>
      </div>
      <SearchForm fields={fields} onSearch={handleSearch} loading={loading} />
      <Card>
        <Table
          rowKey="id"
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
        title={t('order.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={640}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <div className="form-row">
            <Form.Item name="warehouseId" label={t('order.shipWarehouse')} rules={[{ required: true, message: t('common.pleaseSelectWarehouse') }]}>
              <Select
                showSearch
                optionFilterProp="label"
                placeholder={t('order.shipWarehousePlaceholder')}
                options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || t('common.noRegion')}）` }))}
              />
            </Form.Item>
            <Form.Item name="region" label={t('common.salesRegion')} rules={[{ required: true, message: t('common.pleaseSelectRegion') }]}>
              <Select placeholder={t('common.pleaseSelectRegion')} options={SALES_REGIONS.map((r) => ({ value: r, label: r }))} />
            </Form.Item>
          </div>
          <Form.Item name="customerId" label={t('order.customer')} rules={[{ required: true, message: t('order.customerRequired') }]}>
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('order.customerPlaceholder')}
              options={customers.map((cu) => ({
                value: cu.id,
                label: cu.region ? `${cu.name}（${cu.region}）` : cu.name,
              }))}
            />
          </Form.Item>
          <Form.Item name="remark" label={t('common.remark')}>
            <Input.TextArea rows={2} />
          </Form.Item>
          <Divider orientation="left" className="order-divider">
            {t('order.items')}
          </Divider>
          <Form.List name="items">
            {(fields, { add, remove }) => (
              <>
                {fields.map(({ key, name, ...rest }) => (
                  <Space key={key} align="baseline" className="order-item-row">
                    <Form.Item
                      {...rest}
                      name={[name, 'productId']}
                      rules={[{ required: true, message: t('order.selectProduct') }]}
                      className="order-item-product"
                    >
                      <Select
                        placeholder={t('order.selectProduct')}
                        showSearch
                        optionFilterProp="label"
                        options={products.map((p) => ({
                          value: p.id,
                          label: `${p.name}（${formatProductPrice(p.price, p.currency)}）`,
                        }))}
                      />
                    </Form.Item>
                    <Form.Item
                      {...rest}
                      name={[name, 'quantity']}
                      rules={[{ required: true, message: t('common.pleaseEnterQuantity') }]}
                      className="order-item-qty"
                    >
                      <InputNumber min={1} precision={0} placeholder={t('common.quantity')} className="full-width" />
                    </Form.Item>
                    <Button type="link" danger onClick={() => remove(name)}>
                      {t('common.delete')}
                    </Button>
                  </Space>
                ))}
                <Button type="dashed" onClick={() => add({ quantity: 1 })} block icon={<PlusOutlined />}>
                  {t('order.addItem')}
                </Button>
              </>
            )}
          </Form.List>
        </Form>
      </Modal>

      <Drawer maskClosable={false} title={t('order.detail')} width={520} open={detailOpen} onClose={() => setDetailOpen(false)}>
        {detail && (
          <>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label={t('order.orderNo')}>{detail.orderNo}</Descriptions.Item>
              <Descriptions.Item label={t('order.shipWarehouse')}>
                {warehouses.find((w) => w.id === detail.warehouseId)?.name || `-${detail.warehouseId}-`}
              </Descriptions.Item>
              <Descriptions.Item label={t('common.salesRegion')}>{detail.region || '-'}</Descriptions.Item>
              <Descriptions.Item label={t('order.customer')}>{detail.customerName || '-'}</Descriptions.Item>
              <Descriptions.Item label={t('common.phone')}>{detail.customerPhone || '-'}</Descriptions.Item>
              <Descriptions.Item label={t('common.status')}>
                {STATUS_LABEL[detail.status] ? t(STATUS_LABEL[detail.status]) : detail.status}
              </Descriptions.Item>
              <Descriptions.Item label={t('order.totalAmount')}>¥{detail.totalAmount.toFixed(2)}</Descriptions.Item>
              <Descriptions.Item label={t('common.remark')}>{detail.remark || '-'}</Descriptions.Item>
              <Descriptions.Item label={t('common.createdAt')}>
                {dayjs(detail.createdAt).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            </Descriptions>
            <h4 className="order-detail-items-title">{t('order.items')}</h4>
            <Table
              rowKey="id"
              size="small"
              pagination={false}
              columns={[
                { title: t('common.product'), dataIndex: 'productName' },
                { title: t('order.unitPrice'), dataIndex: 'unitPrice', render: (v: number) => `¥${v.toFixed(2)}` },
                { title: t('common.quantity'), dataIndex: 'quantity' },
                { title: t('order.subtotal'), dataIndex: 'amount', render: (v: number) => `¥${v.toFixed(2)}` },
              ]}
              dataSource={detail.items || []}
            />
          </>
        )}
      </Drawer>

      <Drawer
        maskClosable={false}
        title={`${t('order.history.title')} · ${historyOrderNo}`}
        width={560}
        open={historyOpen}
        onClose={() => setHistoryOpen(false)}
      >
        <Table
          rowKey="id"
          size="small"
          loading={historyLoading}
          pagination={false}
          locale={{ emptyText: t('order.history.empty') }}
          columns={[
            {
              title: t('order.history.opType'),
              dataIndex: 'opType',
              width: 110,
              render: (v: string) => {
                const l = ORDER_OP_LABEL[v]
                return <Tag color={l ? l.color : undefined}>{l ? t(l.text) : v}</Tag>
              },
            },
            { title: t('order.history.opBy'), dataIndex: 'opByName', width: 100, render: (v: string) => v || '-' },
            {
              title: t('order.history.createdAt'),
              dataIndex: 'createdAt',
              width: 150,
              render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
            },
          ]}
          dataSource={history}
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
      </Drawer>
    </div>
  )
}
