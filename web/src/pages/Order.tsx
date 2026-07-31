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
import { PlusOutlined, ReloadOutlined, DeleteOutlined, EyeOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import {
  getOrderList,
  createOrder,
  updateOrderStatus,
  deleteOrder,
  getOrderById,
  getProductList,
  getWarehouseList,
  getCustomerList,
} from '@/api'
import type { Order, Product, Warehouse, Customer, CreateOrderRequest, OrderItemInput, ListQuery } from '@/types'
import { SALES_REGIONS } from '@/types'
import dayjs from 'dayjs'

const STATUS_LABEL: Record<string, { text: string; color: string }> = {
  pending: { text: '待确认', color: 'orange' },
  paid: { text: '已确认', color: 'blue' },
  shipped: { text: '已发货', color: 'cyan' },
  completed: { text: '已完成', color: 'green' },
  cancelled: { text: '已取消', color: 'red' },
  returned: { text: '已退货', color: 'magenta' },
}

// 状态机：每个状态允许触发的下一步动作（与后端 CanTransitionOrder 保持一致）
const NEXT_ACTIONS: Record<string, { to: string; label: string; danger?: boolean }[]> = {
  pending: [
    { to: 'paid', label: '确认' },
    { to: 'cancelled', label: '取消', danger: true },
  ],
  paid: [
    { to: 'shipped', label: '发货' },
    { to: 'cancelled', label: '取消', danger: true },
  ],
  shipped: [
    { to: 'completed', label: '完成' },
    { to: 'returned', label: '退货', danger: true },
  ],
  completed: [{ to: 'returned', label: '退货', danger: true }],
  returned: [],
  cancelled: [],
}

export default function Order() {
  const [data, setData] = useState<Order[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [products, setProducts] = useState<Product[]>([])
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [customers, setCustomers] = useState<Customer[]>([])
  const [detail, setDetail] = useState<Order | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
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
      message.success('订单创建成功')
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

  const changeStatus = async (order: Order, status: string) => {
    try {
      await updateOrderStatus(order.id, { status })
      message.success('状态已更新')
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
      message.success('删除成功')
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Order> = [
    { title: '订单号', dataIndex: 'orderNo', width: 180 },
    { title: '客户', dataIndex: 'customerName', width: 120 },
    {
      title: '仓库',
      dataIndex: 'warehouseId',
      width: 120,
      render: (id: number) => warehouses.find((w) => w.id === id)?.name || `-${id}-`,
    },
    {
      title: '销售区域',
      dataIndex: 'region',
      width: 90,
      render: (v: string) => (v ? <Tag color="blue">{v}</Tag> : '-'),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (s: string) => {
        const l = STATUS_LABEL[s]
        return <Tag color={l?.color}>{l?.text || s}</Tag>
      },
    },
    { title: '金额', dataIndex: 'totalAmount', width: 110, render: (v: number) => `¥${v.toFixed(2)}` },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      width: 170,
      render: (t: string) => (t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 260,
      render: (_, r) => {
        const actions = NEXT_ACTIONS[r.status] || []
        return (
          <Space size="small" wrap>
            <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => openDetail(r.id)}>
              详情
            </Button>
            {actions.map((a) =>
              a.danger ? (
                <Popconfirm key={a.to} title={`确认${a.label}该订单？`} onConfirm={() => changeStatus(r, a.to)}>
                  <Button type="link" size="small" danger>
                    {a.label}
                  </Button>
                </Popconfirm>
              ) : (
                <Button key={a.to} type="link" size="small" onClick={() => changeStatus(r, a.to)}>
                  {a.label}
                </Button>
              ),
            )}
            <Popconfirm title="确认删除？" onConfirm={() => handleDelete(r.id)}>
              <Button type="link" size="small" danger icon={<DeleteOutlined />}>
                删除
              </Button>
            </Popconfirm>
          </Space>
        )
      },
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>订单管理</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建订单
          </Button>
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
            showTotal: (t) => `共 ${t} 条`,
            onChange: (p, s) => setQuery({ page: p, size: s }),
          }}
        />
      </Card>

      <Modal
        title="新建订单"
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={640}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Space size="large" style={{ display: 'flex' }}>
            <Form.Item name="warehouseId" label="发货仓库" rules={[{ required: true, message: '请选择仓库' }]} style={{ flex: 1 }}>
              <Select
                showSearch
                optionFilterProp="label"
                placeholder="选择发货仓库"
                options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || '不限区域'}）` }))}
              />
            </Form.Item>
            <Form.Item name="region" label="销售区域" rules={[{ required: true, message: '请选择销售区域' }]} style={{ flex: 1 }}>
              <Select placeholder="选择销售区域" options={SALES_REGIONS.map((r) => ({ value: r, label: r }))} />
            </Form.Item>
          </Space>
          <Form.Item name="customerId" label="客户" rules={[{ required: true, message: '请选择客户' }]}>
            <Select
              showSearch
              optionFilterProp="label"
              placeholder="选择关联客户"
              options={customers.map((cu) => ({
                value: cu.id,
                label: cu.region ? `${cu.name}（${cu.region}）` : cu.name,
              }))}
            />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
          <Divider orientation="left" style={{ marginTop: 0 }}>
            订单明细
          </Divider>
          <Form.List name="items">
            {(fields, { add, remove }) => (
              <>
                {fields.map(({ key, name, ...rest }) => (
                  <Space key={key} align="baseline" style={{ display: 'flex', marginBottom: 8 }}>
                    <Form.Item
                      {...rest}
                      name={[name, 'productId']}
                      rules={[{ required: true, message: '选择商品' }]}
                      style={{ width: 280 }}
                    >
                      <Select
                        placeholder="选择商品"
                        showSearch
                        optionFilterProp="label"
                        options={products.map((p) => ({
                          value: p.id,
                          label: `${p.name}（¥${p.price.toFixed(2)}）`,
                        }))}
                      />
                    </Form.Item>
                    <Form.Item
                      {...rest}
                      name={[name, 'quantity']}
                      rules={[{ required: true, message: '数量' }]}
                      style={{ width: 120 }}
                    >
                      <InputNumber min={1} precision={0} placeholder="数量" style={{ width: '100%' }} />
                    </Form.Item>
                    <Button type="link" danger onClick={() => remove(name)}>
                      删除
                    </Button>
                  </Space>
                ))}
                <Button type="dashed" onClick={() => add({ quantity: 1 })} block icon={<PlusOutlined />}>
                  添加明细
                </Button>
              </>
            )}
          </Form.List>
        </Form>
      </Modal>

      <Drawer title="订单详情" width={520} open={detailOpen} onClose={() => setDetailOpen(false)}>
        {detail && (
          <>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="订单号">{detail.orderNo}</Descriptions.Item>
              <Descriptions.Item label="发货仓库">
                {warehouses.find((w) => w.id === detail.warehouseId)?.name || `-${detail.warehouseId}-`}
              </Descriptions.Item>
              <Descriptions.Item label="销售区域">{detail.region || '-'}</Descriptions.Item>
              <Descriptions.Item label="客户">{detail.customerName || '-'}</Descriptions.Item>
              <Descriptions.Item label="电话">{detail.customerPhone || '-'}</Descriptions.Item>
              <Descriptions.Item label="状态">
                {STATUS_LABEL[detail.status]?.text || detail.status}
              </Descriptions.Item>
              <Descriptions.Item label="总金额">¥{detail.totalAmount.toFixed(2)}</Descriptions.Item>
              <Descriptions.Item label="备注">{detail.remark || '-'}</Descriptions.Item>
              <Descriptions.Item label="创建时间">
                {dayjs(detail.createdAt).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            </Descriptions>
            <h4 style={{ marginTop: 16 }}>明细</h4>
            <Table
              rowKey="id"
              size="small"
              pagination={false}
              columns={[
                { title: '商品', dataIndex: 'productName' },
                { title: '单价', dataIndex: 'unitPrice', render: (v: number) => `¥${v.toFixed(2)}` },
                { title: '数量', dataIndex: 'quantity' },
                { title: '小计', dataIndex: 'amount', render: (v: number) => `¥${v.toFixed(2)}` },
              ]}
              dataSource={detail.items || []}
            />
          </>
        )}
      </Drawer>
    </div>
  )
}
