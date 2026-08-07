import { useEffect, useState, useCallback, useMemo } from 'react'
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
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import type { FormInstance } from 'antd/es/form'
import {
  getPurchaseList,
  createPurchase,
  confirmPurchase,
  deletePurchase,
  getPurchaseById,
  getProductList,
  getProductDetail,
  getWarehouseList,
  getSupplierList,
} from '@/api'
import type { PurchaseOrder, Product, ProductSku, Warehouse, Supplier, CreatePurchaseOrderRequest, PurchaseOrderItemInput, ListQuery } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { buildOrder } from '@/utils/tableSort'
import dayjs from 'dayjs'
import './Purchase.less'

const STATUS_LABEL: Record<string, string> = {
  pending: 'purchase.statusPending',
  completed: 'purchase.statusCompleted',
  cancelled: 'purchase.statusCancelled',
}

const STATUS_COLOR: Record<string, string> = {
  pending: 'orange',
  completed: 'green',
  cancelled: 'red',
}

interface ItemRowProps {
  name: number
  rest: Record<string, unknown>
  products: Product[]
  skuMap: Record<number, ProductSku[]>
  setSkuMap: React.Dispatch<React.SetStateAction<Record<number, ProductSku[]>>>
  onRemove: () => void
  t: (key: string) => string
  form: FormInstance
}

function PurchaseItemRow({ name, rest, products, skuMap, setSkuMap, onRemove, t, form }: ItemRowProps) {
  const productId = Form.useWatch(['items', name, 'productId'], form)

  useEffect(() => {
    if (!productId || skuMap[productId]) return
    getProductDetail(productId)
      .then((res) => {
        setSkuMap((prev) => ({ ...prev, [productId]: res.data.skus || [] }))
      })
      .catch(() => {
        // 拦截器已处理
      })
  }, [productId, skuMap, setSkuMap])

  useEffect(() => {
    const skuId = form.getFieldValue(['items', name, 'skuId'])
    const skus = skuMap[productId] || []
    if (productId && skuId && !skus.find((s) => s.id === skuId)) {
      form.setFieldValue(['items', name, 'skuId'], undefined)
    }
  }, [productId, skuMap, name, form])

  const skuOptions = useMemo(() => {
    return (skuMap[productId] || []).map((sku) => {
      let spec = ''
      try {
        const arr = JSON.parse(sku.specSnapshot || '[]') as { name: string; value: string }[]
        spec = arr.map((kv) => kv.value).join('/')
      } catch {
        spec = ''
      }
      const label = spec ? `${sku.skuCode}（${spec}）` : sku.skuCode
      return { value: sku.id, label }
    })
  }, [productId, skuMap])

  return (
    <Space align="baseline" className="purchase-item-row">
      <Form.Item
        {...rest}
        name={[name, 'productId']}
        rules={[{ required: true, message: t('order.selectProduct') }]}
        className="purchase-item-product"
      >
        <Select
          placeholder={t('order.selectProduct')}
          showSearch
          optionFilterProp="label"
          options={products.map((p) => ({
            value: p.id,
            label: p.name,
          }))}
        />
      </Form.Item>
      <Form.Item
        {...rest}
        name={[name, 'skuId']}
        rules={[{ required: true, message: t('purchase.selectSku') }]}
        className="purchase-item-sku"
      >
        <Select
          placeholder={t('purchase.selectSku')}
          showSearch
          optionFilterProp="label"
          options={skuOptions}
          disabled={!productId}
        />
      </Form.Item>
      <Form.Item
        {...rest}
        name={[name, 'quantity']}
        rules={[{ required: true, message: t('common.pleaseEnterQuantity') }]}
        className="purchase-item-qty"
      >
        <InputNumber min={1} precision={0} placeholder={t('common.quantity')} className="full-width" />
      </Form.Item>
      <Form.Item
        {...rest}
        name={[name, 'unitPrice']}
        rules={[{ required: true, message: t('purchase.unitPriceRequired') }]}
        className="purchase-item-price"
      >
        <InputNumber min={0} precision={2} placeholder={t('purchase.unitPrice')} className="full-width" />
      </Form.Item>
      <Button type="link" danger onClick={onRemove}>
        {t('common.delete')}
      </Button>
    </Space>
  )
}

export default function Purchase() {
  const { t } = useTranslation()
  const [data, setData] = useState<PurchaseOrder[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [products, setProducts] = useState<Product[]>([])
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [suppliers, setSuppliers] = useState<Supplier[]>([])
  const [skuMap, setSkuMap] = useState<Record<number, ProductSku[]>>({})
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

  const statusOptions: SearchField['options'] = Object.entries(STATUS_LABEL).map(([value, key]) => ({
    value,
    label: t(key),
  }))

  const fields: SearchField[] = [
    { name: 'orderNo', label: t('purchase.orderNo'), type: 'input', placeholder: t('purchase.orderNo') },
    { name: 'supplierName', label: t('purchase.supplier'), type: 'input', placeholder: t('purchase.supplier') },
    { name: 'status', label: t('common.status'), type: 'select', options: statusOptions },
    { name: 'createdAt', label: t('common.createdAt'), type: 'dateRange' },
    {
      name: 'warehouseId',
      label: t('common.warehouse'),
      type: 'select',
      options: warehouses.map((w) => ({ value: w.id, label: w.name })),
    },
    { name: 'updatedAt', label: t('common.updatedAt'), type: 'dateRange' },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setQuery((prev) => ({ page: 1, size: prev.size, ...values }))
  }

  const openCreate = async () => {
    await loadOptions()
    form.resetFields()
    form.setFieldsValue({ items: [{ productId: undefined, skuId: undefined, quantity: 1, unitPrice: 0 }] })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      const items: PurchaseOrderItemInput[] = (v.items || []).map(
        (it: { productId: number; skuId: number; quantity: number; unitPrice: number }) => ({
          productId: it.productId,
          skuId: it.skuId,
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
      message.success(t('purchase.created'))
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
      message.success(t('purchase.inboundSuccess'))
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
      message.success(t('common.deleted'))
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<PurchaseOrder> = [
    { title: t('purchase.orderNo'), dataIndex: 'orderNo', width: 180 },
    { title: t('purchase.supplier'), dataIndex: 'supplierName', width: 140 },
    {
      title: t('purchase.receiveWarehouse'),
      dataIndex: 'warehouseId',
      width: 120,
      render: (id: number) => warehouses.find((w) => w.id === id)?.name || `-${id}-`,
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
      width: 200,
      render: (_, r) => (
        <Space size="small">
          <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => openDetail(r.id)}>
            {t('common.detail')}
          </Button>
          {r.status === 'pending' && (
            <Button type="link" size="small" icon={<CheckCircleOutlined />} onClick={() => handleConfirm(r)}>
              {t('purchase.confirmInbound')}
            </Button>
          )}
          <Popconfirm title={t('common.confirmDelete')} onConfirm={() => handleDelete(r.id)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              {t('common.delete')}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div className="purchase-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.purchases')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            {t('purchase.add')}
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
        title={t('purchase.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={760}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <div className="form-row">
            <Form.Item name="supplierId" label={t('purchase.supplier')} rules={[{ required: true, message: t('purchase.supplierRequired') }]}>
              <Select
                showSearch
                optionFilterProp="label"
                placeholder={t('purchase.supplierPlaceholder')}
                options={suppliers.map((s) => ({ value: s.id, label: s.name }))}
              />
            </Form.Item>
            <Form.Item name="warehouseId" label={t('purchase.receiveWarehouse')} rules={[{ required: true, message: t('common.pleaseSelectWarehouse') }]}>
              <Select
                showSearch
                optionFilterProp="label"
                placeholder={t('purchase.receiveWarehousePlaceholder')}
                options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || t('common.noRegion')}）` }))}
              />
            </Form.Item>
          </div>
          <Form.Item name="remark" label={t('common.remark')}>
            <Input.TextArea rows={2} />
          </Form.Item>
          <Divider orientation="left" className="purchase-divider">
            {t('purchase.items')}
          </Divider>
          <Form.List name="items">
            {(fields, { add, remove }) => (
              <>
                {fields.map(({ key, name, ...rest }) => (
                  <PurchaseItemRow
                    key={key}
                    name={name}
                    rest={rest}
                    products={products}
                    skuMap={skuMap}
                    setSkuMap={setSkuMap}
                    onRemove={() => remove(name)}
                    t={t}
                    form={form}
                  />
                ))}
                <Button type="dashed" onClick={() => add({ quantity: 1, unitPrice: 0 })} block icon={<PlusOutlined />}>
                  {t('purchase.addItem')}
                </Button>
              </>
            )}
          </Form.List>
        </Form>
      </Modal>

      <Drawer maskClosable={false} title={t('purchase.detail')} width={560} open={detailOpen} onClose={() => setDetailOpen(false)}>
        {detail && (
          <>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label={t('purchase.orderNo')}>{detail.orderNo}</Descriptions.Item>
              <Descriptions.Item label={t('purchase.supplier')}>{detail.supplierName || '-'}</Descriptions.Item>
              <Descriptions.Item label={t('purchase.receiveWarehouse')}>
                {warehouses.find((w) => w.id === detail.warehouseId)?.name || `-${detail.warehouseId}-`}
              </Descriptions.Item>
              <Descriptions.Item label={t('common.status')}>
                {STATUS_LABEL[detail.status] ? t(STATUS_LABEL[detail.status]) : detail.status}
              </Descriptions.Item>
              <Descriptions.Item label={t('order.totalAmount')}>¥{detail.totalAmount.toFixed(2)}</Descriptions.Item>
              <Descriptions.Item label={t('common.remark')}>{detail.remark || '-'}</Descriptions.Item>
              <Descriptions.Item label={t('common.createdAt')}>
                {dayjs(detail.createdAt).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            </Descriptions>
            <h4 className="purchase-detail-items-title">{t('purchase.items')}</h4>
            <Table
              rowKey="id"
              size="small"
              pagination={false}
              columns={[
                { title: t('common.product'), dataIndex: 'productName' },
                { title: t('common.sku'), dataIndex: 'skuCode' },
                {
                  title: t('product.spec'),
                  dataIndex: 'specs',
                  render: (v: string) => {
                    try {
                      const arr = JSON.parse(v || '[]') as { name: string; value: string }[]
                      return arr.map((kv) => `${kv.name}:${kv.value}`).join(' / ') || '-'
                    } catch {
                      return v || '-'
                    }
                  },
                },
                { title: t('purchase.unitPrice'), dataIndex: 'unitPrice', render: (v: number) => `¥${v.toFixed(2)}` },
                { title: t('common.quantity'), dataIndex: 'quantity' },
                { title: t('order.subtotal'), dataIndex: 'amount', render: (v: number) => `¥${v.toFixed(2)}` },
              ]}
              dataSource={detail.items || []}
            />
          </>
        )}
      </Drawer>
    </div>
  )
}
