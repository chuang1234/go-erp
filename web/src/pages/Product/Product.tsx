import { useEffect, useState, useCallback, useMemo } from 'react'
import { Table, Button, Space, Modal, Form, Input, InputNumber, Select, TreeSelect, message, Popconfirm, Tag, Card, Typography } from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import { getProductList, createProduct, updateProduct, deleteProduct, getCategoryList, getWarehouseList } from '@/api'
import type { Product, Category, Warehouse, CreateProductRequest, UpdateProductRequest, ListQuery } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { PRODUCT_UNITS, PRODUCT_CURRENCIES, unitLabel, formatProductPrice } from '@/utils/productEnums'
import { buildOrder } from '@/utils/tableSort'
import dayjs from 'dayjs'
import './Product.less'

interface CatNode extends Category {
  children?: CatNode[]
}

interface CatTreeOption {
  title: string
  value: number
  key: number
  children?: CatTreeOption[]
}

// 将扁平的分类列表构造成多级树（按 parentId 挂接，并按 sort/ID 排序）。
function buildCatTree(list: Category[]): CatNode[] {
  const map = new Map<number, CatNode>()
  list.forEach((c) => map.set(c.id, { ...c }))
  const roots: CatNode[] = []
  map.forEach((node) => {
    if (node.parentId && node.parentId !== 0 && map.has(node.parentId)) {
      const parent = map.get(node.parentId)!
      if (!parent.children) parent.children = []
      parent.children.push(node)
    } else {
      roots.push(node)
    }
  })
  const sortNodes = (nodes: CatNode[]) => {
    nodes.sort((a, b) => b.sort - a.sort || b.id - a.id)
    nodes.forEach((n) => n.children && sortNodes(n.children))
  }
  sortNodes(roots)
  return roots
}

// 转为 TreeSelect 的 treeData（商品分类可挂任意层级，无需排除自身）。
function toCatTreeOptions(nodes: CatNode[]): CatTreeOption[] {
  return nodes.map((n) => ({
    title: n.name,
    value: n.id,
    key: n.id,
    children: n.children ? toCatTreeOptions(n.children) : undefined,
  }))
}

export default function Product() {
  const { t } = useTranslation()
  const [data, setData] = useState<Product[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [categories, setCategories] = useState<Category[]>([])
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [form] = Form.useForm()

  const loadCategories = useCallback(async () => {
    try {
      const res = await getCategoryList({ page: 1, size: 1000 })
      setCategories(res.data.list || [])
    } catch {
      // 拦截器已处理
    }
  }, [])

  const loadWarehouses = useCallback(async () => {
    try {
      const res = await getWarehouseList({ page: 1, size: 100 })
      setWarehouses(res.data.list || [])
    } catch {
      // 拦截器已处理
    }
  }, [])

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getProductList(query)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [query])

  useEffect(() => {
    loadCategories()
    loadWarehouses()
    loadData()
  }, [loadCategories, loadWarehouses, loadData])

  const categoryTreeOptions = useMemo(() => toCatTreeOptions(buildCatTree(categories)), [categories])

  const unitOptions = useMemo(
    () => PRODUCT_UNITS.map((u) => ({ value: u.code, label: t(u.labelKey) })),
    [t],
  )
  const currencyOptions = useMemo(
    () => PRODUCT_CURRENCIES.map((c) => ({ value: c.code, label: t(c.labelKey) })),
    [t],
  )

  const statusOptions: SearchField['options'] = [
    { label: t('common.onSale'), value: 1 },
    { label: t('common.offShelf'), value: 0 },
  ]

  const fields: SearchField[] = [
    { name: 'name', label: t('common.name'), type: 'input', placeholder: t('common.name') },
    { name: 'sku', label: t('product.sku'), type: 'input', placeholder: t('product.sku') },
    { name: 'categoryId', label: t('product.category'), type: 'treeselect', treeData: categoryTreeOptions },
    { name: 'status', label: t('common.status'), type: 'select', options: statusOptions },
    {
      name: 'warehouseId',
      label: t('common.warehouse'),
      type: 'select',
      options: warehouses.map((w) => ({ value: w.id, label: w.name })),
    },
    { name: 'createdAt', label: t('common.createdAt'), type: 'dateRange' },
    { name: 'updatedAt', label: t('common.updatedAt'), type: 'dateRange' },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setQuery((prev) => ({ page: 1, size: prev.size, ...values }))
  }

  const openAdd = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ status: 1, price: 0, warningThreshold: 0, categoryId: undefined, warehouseIds: [], unit: 'PIECE', currency: 'CNY' })
    setModalOpen(true)
  }

  const openEdit = (r: Product) => {
    setEditing(r)
    form.setFieldsValue({
      sku: r.sku,
      name: r.name,
      categoryId: r.categoryId || undefined,
      warehouseIds: r.warehouseIds || [],
      unit: r.unit,
      price: r.price,
      currency: r.currency || 'CNY',
      warningThreshold: r.warningThreshold || 0,
      description: r.description,
      status: r.status,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      const base = {
        sku: v.sku,
        name: v.name,
        categoryId: v.categoryId,
        warehouseIds: v.warehouseIds || [],
        unit: v.unit,
        price: v.price,
        currency: v.currency,
        warningThreshold: v.warningThreshold,
        description: v.description,
        status: v.status,
      }
      if (editing) {
        const data2: UpdateProductRequest = { ...base }
        await updateProduct(editing.id, data2)
        message.success(t('common.updated'))
      } else {
        const data2: CreateProductRequest = { ...base }
        await createProduct(data2)
        message.success(t('common.created'))
      }
      setModalOpen(false)
      loadData()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleDelete = async (id: number) => {
    try {
      await deleteProduct(id)
      message.success(t('common.deleted'))
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Product> = [
    { title: t('common.id'), dataIndex: 'id', width: 70 },
    { title: t('product.sku'), dataIndex: 'sku', width: 120 },
    { title: t('common.name'), dataIndex: 'name', width: 160 },
    { title: t('product.category'), dataIndex: 'categoryName', width: 110 },
    { title: t('product.unit'), dataIndex: 'unit', width: 70, render: (v: string) => unitLabel(t, v) },
    { title: t('product.price'), dataIndex: 'price', width: 110, render: (v: number, r: Product) => formatProductPrice(v, r.currency) },
    {
      title: t('product.safetyStock'),
      dataIndex: 'warningThreshold',
      width: 110,
      render: (v: number, r: Product) => {
        if (!v || v <= 0) return <Typography.Text type="secondary">{t('common.notSet')}</Typography.Text>
        const low = r.totalStock < v
        return (
          <span>
            {v}
            {low && (
              <Tag color="red" style={{ marginLeft: 4 }}>
                {t('product.alert')}
              </Tag>
            )}
          </span>
        )
      },
    },
    { title: t('product.totalStock'), dataIndex: 'totalStock', width: 90 },
    {
      title: t('product.warehouses'),
      dataIndex: 'warehouseNames',
      width: 180,
      render: (names: string[]) =>
        names && names.length > 0 ? (
          <span>
            {names.map((n) => (
              <Tag key={n} color="blue">
                {n}
              </Tag>
            ))}
          </span>
        ) : (
          <span className="text-muted">—</span>
        ),
    },
    {
      title: t('common.status'),
      dataIndex: 'status',
      width: 90,
      render: (s: number) => (s === 1 ? <Tag color="green">{t('common.onSale')}</Tag> : <Tag color="red">{t('common.offShelf')}</Tag>),
    },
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
      width: 130,
      render: (_, r) => (
        <Space size="small">
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>
            {t('common.edit')}
          </Button>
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
    <div className="product-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.products')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            {t('product.add')}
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
        title={editing ? t('product.edit') : t('product.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <Form.Item name="name" label={t('product.name')} rules={[{ required: true, message: t('common.pleaseEnterName') }]}>
            <Input placeholder={t('product.namePlaceholder')} />
          </Form.Item>
          <Form.Item name="sku" label={t('product.sku')}>
            <Input placeholder={t('common.optional')} />
          </Form.Item>
          <Form.Item name="categoryId" label={t('product.categoryLabel')}>
            <TreeSelect
              treeData={categoryTreeOptions}
              treeDefaultExpandAll
              allowClear
              showSearch
              treeNodeFilterProp="title"
              placeholder={t('product.categoryPlaceholder')}
              className="full-width"
            />
          </Form.Item>
          <Form.Item name="warehouseIds" label={t('product.warehouses')}>
            <Select
              mode="multiple"
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder={t('product.warehousesPlaceholder')}
              options={warehouses.map((w) => ({ value: w.id, label: w.name }))}
            />
          </Form.Item>
          <Form.Item name="unit" label={t('product.unit')}>
            <Select allowClear showSearch optionFilterProp="label" placeholder={t('product.unitPlaceholder')} options={unitOptions} />
          </Form.Item>
          <Form.Item name="price" label={t('product.price')}>
            <InputNumber min={0} precision={2} className="full-width" />
          </Form.Item>
          <Form.Item name="currency" label={t('product.currencyLabel')}>
            <Select showSearch optionFilterProp="label" placeholder={t('product.currencyPlaceholder')} options={currencyOptions} />
          </Form.Item>
          <Form.Item name="warningThreshold" label={t('product.safetyThreshold')} tooltip={t('product.safetyThresholdTooltip')}>
            <InputNumber min={0} precision={0} className="full-width" />
          </Form.Item>
          <Form.Item name="description" label={t('product.description')}>
            <Input.TextArea rows={2} />
          </Form.Item>
          <Form.Item name="status" label={t('common.status')}>
            <Select>
              <Select.Option value={1}>{t('common.onSale')}</Select.Option>
              <Select.Option value={0}>{t('common.offShelf')}</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
