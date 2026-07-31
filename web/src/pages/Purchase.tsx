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
import { PlusOutlined, ReloadOutlined, DeleteOutlined, EyeOutlined, CheckCircleOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import {
  getPurchaseList,
  createPurchase,
  confirmPurchase,
  deletePurchase,
  getPurchaseById,
  getProductList,
  getWarehouseList,
  getSupplierList,
} from '@/api'
import type {
  PurchaseOrder,
  Product,
  Warehouse,
  Supplier,
  CreatePurchaseOrderRequest,
  PurchaseOrderItemInput,
  ListQuery,
} from '@/types'
import dayjs from 'dayjs'

const STATUS_LABEL: Record<string, { text: string; color: string }> = {
  pending: { text: '待入库', color: 'orange' },
  completed: { text: '已入库', color: 'green' },
  cancelled: { text: '已取消', color: 'red' },
}

export default function Purchase() {
  const [data, setData] = useState<PurchaseOrder[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [products, setProducts] = useState<Product[]>([])
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [suppliers, setSuppliers] = useState<Supplier[]>([])
  const [detail, setDetail] = useState<PurchaseOrder | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [form] = Form.useForm()

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getPurchaseList(query)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [query])

  // 选项数据（仓库/商品/供应商）用于表格列与详情展示，必须在初始化时加载，
  // 否则首屏仓库列会显示成 `-<id>-` 而非真实名称。
  const loadOptions = useCallback(async () => {
    try {
      const [pres, wres, sres] = await Promise.all([
        getProductList({ page: 1, size: 200 }),
        getWarehouseList({ page: 1, size: 200 }),
        getSupplierList({ page: 1, size: 200 }),
      ])
      setProducts(pres.data.list || [])
      setWarehouses(wres.data.list || [])
      setSuppliers(sres.data.list || [])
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
    form.setFieldsValue({ items: [{ productId: undefined, quantity: 1, unitPrice: 0 }] })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      const items: PurchaseOrderItemInput[] = (v.items || []).map(
        (it: { productId: number; quantity: number; unitPrice: number }) => ({
          productId: it.productId,
          quantity: it.quantity,
          unitPrice: it.unitPrice,
        }),
      )
      const data2: CreatePurchaseOrderRequest = {
        supplierId: v.supplierId,
        warehouseId: v.warehouseId,
        remark: v.remark,
        items,
      }
      await createPurchase(data2)
      message.success('采购单创建成功')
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
      const res = await getPurchaseById(id)
      setDetail(res.data)
      setDetailOpen(true)
    } catch {
      // 拦截器已处理
    }
  }

  const handleConfirm = async (po: PurchaseOrder) => {
    try {
      await confirmPurchase(po.id)
      message.success('入库成功，库存已更新')
      loadData()
      if (detail && detail.id === po.id) {
        const res = await getPurchaseById(po.id)
        setDetail(res.data)
      }
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    }
  }

  const handleDelete = async (id: number) => {
    try {
      await deletePurchase(id)
      message.success('删除成功')
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<PurchaseOrder> = [
    { title: '采购单号', dataIndex: 'orderNo', width: 180 },
    { title: '供应商', dataIndex: 'supplierName', width: 140 },
    {
      title: '收货仓库',
      dataIndex: 'warehouseId',
      width: 120,
      render: (id: number) => warehouses.find((w) => w.id === id)?.name || `-${id}-`,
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
      width: 200,
      render: (_, r) => (
        <Space size="small">
          <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => openDetail(r.id)}>
            详情
          </Button>
          {r.status === 'pending' && (
            <Button
              type="link"
              size="small"
              icon={<CheckCircleOutlined />}
              onClick={() => handleConfirm(r)}
            >
              确认入库
            </Button>
          )}
          <Popconfirm title="确认删除？" onConfirm={() => handleDelete(r.id)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>采购入库</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建采购单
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
        title="新建采购单"
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={680}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Space size="large" style={{ display: 'flex' }}>
            <Form.Item name="supplierId" label="供应商" rules={[{ required: true, message: '请选择供应商' }]} style={{ flex: 1 }}>
              <Select
                showSearch
                optionFilterProp="label"
                placeholder="选择供应商"
                options={suppliers.map((s) => ({ value: s.id, label: s.name }))}
              />
            </Form.Item>
            <Form.Item name="warehouseId" label="收货仓库" rules={[{ required: true, message: '请选择仓库' }]} style={{ flex: 1 }}>
              <Select
                showSearch
                optionFilterProp="label"
                placeholder="选择收货仓库"
                options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || '不限区域'}）` }))}
              />
            </Form.Item>
          </Space>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
          <Divider orientation="left" style={{ marginTop: 0 }}>
            采购明细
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
                      style={{ width: 240 }}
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
                      style={{ width: 110 }}
                    >
                      <InputNumber min={1} precision={0} placeholder="数量" style={{ width: '100%' }} />
                    </Form.Item>
                    <Form.Item
                      {...rest}
                      name={[name, 'unitPrice']}
                      rules={[{ required: true, message: '采购单价' }]}
                      style={{ width: 130 }}
                    >
                      <InputNumber min={0} precision={2} placeholder="采购单价" style={{ width: '100%' }} />
                    </Form.Item>
                    <Button type="link" danger onClick={() => remove(name)}>
                      删除
                    </Button>
                  </Space>
                ))}
                <Button type="dashed" onClick={() => add({ quantity: 1, unitPrice: 0 })} block icon={<PlusOutlined />}>
                  添加明细
                </Button>
              </>
            )}
          </Form.List>
        </Form>
      </Modal>

      <Drawer title="采购单详情" width={520} open={detailOpen} onClose={() => setDetailOpen(false)}>
        {detail && (
          <>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="采购单号">{detail.orderNo}</Descriptions.Item>
              <Descriptions.Item label="供应商">{detail.supplierName || '-'}</Descriptions.Item>
              <Descriptions.Item label="收货仓库">
                {warehouses.find((w) => w.id === detail.warehouseId)?.name || `-${detail.warehouseId}-`}
              </Descriptions.Item>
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
