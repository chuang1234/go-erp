import { useEffect, useState, useRef, useCallback, useMemo } from 'react'
import {
  Table,
  Button,
  Space,
  Modal,
  Drawer,
  Form,
  Input,
  InputNumber,
  Select,
  TreeSelect,
  message,
  Popconfirm,
  Tag,
  Card,
  Typography,
  Descriptions,
  Empty,
  Divider,
} from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined, EyeOutlined, MinusCircleOutlined } from '@ant-design/icons'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import {
  getProductList,
  createProduct,
  updateProduct,
  deleteProduct,
  getProductDetail,
  addSku,
  updateSku,
  deleteSku,
  addSpec,
  deleteSpec,
  getCategoryList,
  getWarehouseList,
} from '@/api'
import type {
  Product,
  ProductDetail,
  ProductSku,
  ProductSpec,
  SpecKV,
  CreateProductRequest,
  CreateSkuInput,
  UpdateSkuInput,
  AddSpecInput,
  Category,
  Warehouse,
  ListQuery,
} from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import {
  PRODUCT_UNITS,
  PRODUCT_CURRENCIES,
  PRODUCT_STATUS,
  unitLabel,
  formatProductPrice,
  statusLabel,
  statusColor,
} from '@/utils/productEnums'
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

// SPU 弹窗里「规格维护」的表单项结构：维度名 + 多个取值。
interface SpuSpecForm {
  name: string
  values: string[]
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

// 解析 SKU 规格快照 JSON（如 [{"name":"颜色","value":"黑"}]）。
function parseSpecs(json?: string): SpecKV[] {
  if (!json) return []
  try {
    const arr = JSON.parse(json)
    if (Array.isArray(arr)) return arr as SpecKV[]
  } catch {
    // 忽略非法 JSON
  }
  return []
}

// 把「维度名 -> 取值」的映射转成后端需要的 SpecKV[]（丢掉未选的取值）。
function buildSpecsFromMap(map?: Record<string, string>): SpecKV[] {
  const out: SpecKV[] = []
  Object.entries(map || {}).forEach(([name, value]) => {
    if (name && value) out.push({ name, value })
  })
  return out
}

// 把 SKU 快照解析成「维度名 -> 取值」映射，用于编辑 SKU 时预填下拉。
function parseSpecsToMap(json?: string): Record<string, string> {
  const map: Record<string, string> = {}
  parseSpecs(json).forEach((s) => {
    map[s.name] = s.value
  })
  return map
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
  const [spuForm] = Form.useForm()

  // 编辑 SPU 时载入的「原规格目录」，提交时用于差异比对（新增/删除维度）。
  const prevSpecs = useRef<ProductSpec[]>([])

  // 详情抽屉
  const [detailOpen, setDetailOpen] = useState(false)
  const [detail, setDetail] = useState<ProductDetail | null>(null)
  const [detailLoading, setDetailLoading] = useState(false)

  // SKU 弹窗（详情内新增/编辑单个 SKU）
  const [skuModalOpen, setSkuModalOpen] = useState(false)
  const [editingSku, setEditingSku] = useState<ProductSku | null>(null)
  const [skuSubmitting, setSkuSubmitting] = useState(false)
  const [skuForm] = Form.useForm()

  // 规格弹窗（详情内「新增规格维度」）
  const [specModalOpen, setSpecModalOpen] = useState(false)
  const [specSubmitting, setSpecSubmitting] = useState(false)
  const [specForm] = Form.useForm()

  // 监听 SPU 弹窗里的「规格维护」，驱动 SKU 行的规格下拉选项。
  const watchedSpecs = (Form.useWatch('specs', spuForm) as SpuSpecForm[] | undefined) || []

  const loadCategoriesReal = useCallback(async () => {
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
    loadCategoriesReal()
    loadWarehouses()
    loadData()
  }, [loadCategoriesReal, loadWarehouses, loadData])

  const categoryTreeOptions = useMemo(() => toCatTreeOptions(buildCatTree(categories)), [categories])

  const unitOptions = useMemo(
    () => PRODUCT_UNITS.map((u) => ({ value: u.code, label: t(u.labelKey) })),
    [t],
  )
  const currencyOptions = useMemo(
    () => PRODUCT_CURRENCIES.map((c) => ({ value: c.code, label: t(c.labelKey) })),
    [t],
  )
  const statusOptions: SearchField['options'] = PRODUCT_STATUS.map((s) => ({
    label: t(s.labelKey),
    value: s.code,
  }))

  const fields: SearchField[] = [
    { name: 'name', label: t('common.name'), type: 'input', placeholder: t('common.name') },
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
    prevSpecs.current = []
    spuForm.resetFields()
    spuForm.setFieldsValue({
      status: 'on_sale',
      unit: 'PIECE',
      currency: 'CNY',
      warehouseIds: [],
      specs: [],
      skus: [{ skuCode: '', price: 0, currency: 'CNY', warningThreshold: 0 }],
    })
    setModalOpen(true)
  }

  const openEdit = async (r: Product) => {
    setEditing(r)
    // 拉详情以预填规格维护（编辑 SPU 时也允许维护规格维度/取值）。
    let specs: ProductSpec[] = []
    try {
      const res = await getProductDetail(r.id)
      specs = res.data.specs || []
    } catch {
      // 拦截器已处理
    }
    prevSpecs.current = specs
    spuForm.resetFields()
    spuForm.setFieldsValue({
      name: r.name,
      categoryId: r.categoryId || undefined,
      brand: r.brand,
      unit: r.unit,
      image: r.image,
      description: r.description,
      status: r.status,
      warehouseIds: r.warehouseIds || [],
      specs: specs.map((s) => ({ name: s.name, values: s.values || [] })),
    })
    setModalOpen(true)
  }

  // 编辑 SPU 时，对比原规格目录，调 addSpec/deleteSpec 做增量同步。
  const reconcileSpecs = async (productId: number, cur: SpuSpecForm[]) => {
    const prev = prevSpecs.current
    const prevByName = new Map(prev.map((p) => [p.name, p]))
    for (const d of cur) {
      const before = prevByName.get(d.name)
      if (!before) {
        await addSpec(productId, { name: d.name, values: d.values || [] })
      } else {
        const newVals = (d.values || []).filter((x) => x && !before.values.includes(x))
        if (newVals.length) await addSpec(productId, { name: d.name, values: newVals })
      }
    }
    for (const p of prev) {
      if (!cur.find((d) => d.name === p.name)) {
        await deleteSpec(productId, p.id)
      }
    }
  }

  const handleSubmit = async () => {
    try {
      const v = await spuForm.validateFields()
      setSubmitting(true)
      const base = {
        name: v.name ?? '',
        categoryId: v.categoryId,
        brand: v.brand,
        unit: v.unit,
        image: v.image,
        description: v.description,
        status: v.status,
        warehouseIds: v.warehouseIds || [],
      }
      if (editing) {
        await updateProduct(editing.id, base)
        await reconcileSpecs(editing.id, (v.specs as SpuSpecForm[]) || [])
        message.success(t('common.updated'))
      } else {
        const skus = ((v.skus || []) as Array<Record<string, any>>)
        if (!skus.length || !skus[0]?.skuCode) {
          message.warning(t('product.atLeastOneSku'))
          setSubmitting(false)
          return
        }
        const payload: CreateProductRequest = {
          ...base,
          skus: skus.map((s) => ({
            skuCode: s.skuCode,
            price: s.price ?? 0,
            costPrice: s.costPrice ?? 0,
            currency: s.currency || 'CNY',
            warningThreshold: s.warningThreshold ?? 0,
            barcode: s.barcode || '',
            specs: buildSpecsFromMap(s.specMap),
          })),
        }
        await createProduct(payload)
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

  // ---------- 详情 / SKU / 规格 ----------
  const openDetail = async (r: Product) => {
    setDetailOpen(true)
    setDetailLoading(true)
    setDetail(null)
    try {
      const res = await getProductDetail(r.id)
      setDetail(res.data)
    } catch {
      // 拦截器已处理
    } finally {
      setDetailLoading(false)
    }
  }

  const refreshDetail = async () => {
    if (!detail) return
    try {
      const res = await getProductDetail(detail.id)
      setDetail(res.data)
    } catch {
      // 拦截器已处理
    }
  }

  const openAddSku = () => {
    setEditingSku(null)
    skuForm.resetFields()
    skuForm.setFieldsValue({ currency: 'CNY', status: 'on_sale', price: 0, costPrice: 0, warningThreshold: 0, specMap: {} })
    setSkuModalOpen(true)
  }

  const openEditSku = (sku: ProductSku) => {
    setEditingSku(sku)
    skuForm.resetFields()
    skuForm.setFieldsValue({
      skuCode: sku.skuCode,
      price: sku.price,
      costPrice: sku.costPrice,
      currency: sku.currency || 'CNY',
      warningThreshold: sku.warningThreshold,
      barcode: sku.barcode,
      status: sku.status,
      specMap: parseSpecsToMap(sku.specSnapshot),
    })
    setSkuModalOpen(true)
  }

  const handleSkuSubmit = async () => {
    if (!detail) return
    try {
      const v = await skuForm.validateFields()
      setSkuSubmitting(true)
      const specs = buildSpecsFromMap(v.specMap)
      if (editingSku) {
        const payload: UpdateSkuInput = {
          skuCode: v.skuCode,
          price: v.price,
          costPrice: v.costPrice,
          currency: v.currency,
          warningThreshold: v.warningThreshold,
          barcode: v.barcode,
          status: v.status,
          specs,
        }
        await updateSku(editingSku.id, payload)
        message.success(t('common.updated'))
      } else {
        const payload: CreateSkuInput = {
          skuCode: v.skuCode,
          price: v.price ?? 0,
          costPrice: v.costPrice ?? 0,
          currency: v.currency || 'CNY',
          warningThreshold: v.warningThreshold ?? 0,
          barcode: v.barcode || '',
          status: v.status || 'on_sale',
          specs,
        }
        await addSku(detail.id, payload)
        message.success(t('common.created'))
      }
      setSkuModalOpen(false)
      refreshDetail()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSkuSubmitting(false)
    }
  }

  const handleDeleteSku = async (skuId: number) => {
    try {
      await deleteSku(skuId)
      message.success(t('common.deleted'))
      refreshDetail()
    } catch {
      // 拦截器已处理
    }
  }

  const handleDeleteSpec = async (specId: number) => {
    if (!detail) return
    try {
      await deleteSpec(detail.id, specId)
      message.success(t('common.deleted'))
      refreshDetail()
    } catch {
      // 拦截器已处理
    }
  }

  const openAddSpec = () => {
    specForm.resetFields()
    setSpecModalOpen(true)
  }

  const handleSpecSubmit = async () => {
    if (!detail) return
    try {
      const v = await specForm.validateFields()
      setSpecSubmitting(true)
      const payload: AddSpecInput = { name: v.name, values: v.values || [] }
      await addSpec(detail.id, payload)
      message.success(t('common.created'))
      setSpecModalOpen(false)
      refreshDetail()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSpecSubmitting(false)
    }
  }

  // ---------- 列表列 ----------
  const columns: ColumnsType<Product> = [
    { title: t('common.id'), dataIndex: 'id', width: 70 },
    { title: t('common.name'), dataIndex: 'name', width: 160 },
    { title: t('product.category'), dataIndex: 'categoryName', width: 110 },
    { title: t('product.unit'), dataIndex: 'unit', width: 70, render: (v: string) => unitLabel(t, v) },
    { title: t('product.skuCount'), dataIndex: 'skuCount', width: 90 },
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
      render: (s: string) => <Tag color={statusColor(s)}>{statusLabel(t, s)}</Tag>,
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
      width: 180,
      render: (_, r) => (
        <Space size="small">
          <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => openDetail(r)}>
            {t('product.viewDetail')}
          </Button>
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

  // 详情抽屉内的 SKU 列
  const skuColumns: ColumnsType<ProductSku> = [
    { title: t('product.skuCode'), dataIndex: 'skuCode', width: 130 },
    {
      title: t('product.specs'),
      dataIndex: 'specSnapshot',
      width: 180,
      render: (json: string) => {
        const specs = parseSpecs(json)
        return specs.length ? (
          <span>
            {specs.map((s, i) => (
              <Tag key={i}>
                {s.name}:{s.value}
              </Tag>
            ))}
          </span>
        ) : (
          <span className="text-muted">—</span>
        )
      },
    },
    {
      title: t('product.skuPrice'),
      dataIndex: 'price',
      width: 120,
      render: (v: number, r: ProductSku) => formatProductPrice(v, r.currency),
    },
    { title: t('product.skuWarning'), dataIndex: 'warningThreshold', width: 100 },
    { title: t('product.skuBarcode'), dataIndex: 'barcode', width: 120, render: (v: string) => v || '—' },
    {
      title: t('common.status'),
      dataIndex: 'status',
      width: 90,
      render: (s: string) => <Tag color={statusColor(s)}>{statusLabel(t, s)}</Tag>,
    },
    {
      title: t('common.actions'),
      key: 'action',
      width: 130,
      render: (_, r) => (
        <Space size="small">
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEditSku(r)}>
            {t('common.edit')}
          </Button>
          <Popconfirm title={t('common.confirmDelete')} onConfirm={() => handleDeleteSku(r.id)}>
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

      {/* SPU 新增 / 编辑 */}
      <Modal
        maskClosable={false}
        title={editing ? t('product.edit') : t('product.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
        width={720}
      >
        <Form form={spuForm} layout="vertical" className="modal-form">
          <Form.Item name="name" label={t('product.name')} rules={[{ required: true, message: t('common.pleaseEnterName') }]}>
            <Input placeholder={t('product.namePlaceholder')} />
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
          <Form.Item name="brand" label={t('product.brandLabel')}>
            <Input placeholder={t('product.brandPlaceholder')} />
          </Form.Item>
          <Form.Item name="unit" label={t('product.unit')}>
            <Select allowClear showSearch optionFilterProp="label" placeholder={t('product.unitPlaceholder')} options={unitOptions} />
          </Form.Item>
          <Form.Item name="image" label={t('product.imageLabel')}>
            <Input placeholder={t('product.imagePlaceholder')} />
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
          <Form.Item name="description" label={t('product.description')}>
            <Input.TextArea rows={2} />
          </Form.Item>
          <Form.Item name="status" label={t('common.status')}>
            <Select>
              {PRODUCT_STATUS.map((s) => (
                <Select.Option key={s.code} value={s.code}>
                  {t(s.labelKey)}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>

          {/* 规格维护：定义该 SPU 有哪些规格维度、各有哪些取值（取值以标签展示=详情） */}
          <Form.Item label={t('product.specManagement')}>
            <Form.List name="specs">
              {(fields, { add, remove }) => (
                <>
                  {fields.map((field) => (
                    <Card
                      size="small"
                      key={field.key}
                      className="spec-card"
                      title={`${t('product.spec')} #${field.name + 1}`}
                      extra={fields.length > 1 ? <MinusCircleOutlined onClick={() => remove(field.name)} /> : null}
                    >
                      <Form.Item
                        name={[field.name, 'name']}
                        label={t('product.specName')}
                        rules={[{ required: true, message: t('common.pleaseEnterName') }]}
                      >
                        <Input placeholder={t('product.specNamePlaceholder')} />
                      </Form.Item>
                      <Form.Item name={[field.name, 'values']} label={t('product.specValues')} rules={[{ required: true }]}>
                        <Select mode="tags" placeholder={t('product.specValuesPlaceholder')} />
                      </Form.Item>
                    </Card>
                  ))}
                  <Button type="dashed" block icon={<PlusOutlined />} onClick={() => add({ name: '', values: [] })}>
                    {t('product.addSpec')}
                  </Button>
                </>
              )}
            </Form.List>
          </Form.Item>

          {/* 仅新建时维护 SKU；每个 SKU 的规格从上方「规格维护」下拉选择 */}
          {!editing && (
            <Form.Item label={t('product.skus')} required>
              <Form.List
                name="skus"
                initialValue={[{ skuCode: '', price: 0, currency: 'CNY', warningThreshold: 0 }]}
              >
                {(fields, { add, remove }) => (
                  <>
                    {fields.map((field) => (
                      <Card
                        size="small"
                        key={field.key}
                        className="sku-card"
                        title={`${t('product.sku')} #${field.name + 1}`}
                        extra={
                          fields.length > 1 ? (
                            <MinusCircleOutlined onClick={() => remove(field.name)} />
                          ) : null
                        }
                      >
                        <Form.Item
                          name={[field.name, 'skuCode']}
                          label={t('product.skuCode')}
                          rules={[{ required: true, message: t('product.skuCodeRequired') }]}
                        >
                          <Input placeholder={t('product.skuCode')} />
                        </Form.Item>
                        {/* 规格下拉：从 SPU 弹窗定义的「规格维护」里取维度与取值 */}
                        {watchedSpecs.length > 0 ? (
                          <div className="sku-spec-select">
                            {watchedSpecs.map((dim) => (
                              <Form.Item
                                key={dim.name}
                                name={[field.name, 'specMap', dim.name]}
                                label={`${t('product.spec')}: ${dim.name}`}
                              >
                                <Select
                                  allowClear
                                  placeholder={t('product.specValuePlaceholder')}
                                  options={(dim.values || []).map((val) => ({ value: val, label: val }))}
                                />
                              </Form.Item>
                            ))}
                          </div>
                        ) : (
                          <Typography.Paragraph type="secondary" className="text-muted">
                            {t('product.noSpecYet')}
                          </Typography.Paragraph>
                        )}
                        <Form.Item name={[field.name, 'price']} label={t('product.skuPrice')}>
                          <InputNumber min={0} precision={2} className="full-width" />
                        </Form.Item>
                        <Form.Item name={[field.name, 'currency']} label={t('product.skuCurrency')}>
                          <Select options={currencyOptions} />
                        </Form.Item>
                        <Form.Item name={[field.name, 'warningThreshold']} label={t('product.skuWarning')}>
                          <InputNumber min={0} precision={0} className="full-width" />
                        </Form.Item>
                        <Form.Item name={[field.name, 'barcode']} label={t('product.skuBarcode')}>
                          <Input placeholder={t('product.skuBarcode')} />
                        </Form.Item>
                      </Card>
                    ))}
                    <Button
                      type="dashed"
                      block
                      icon={<PlusOutlined />}
                      onClick={() => add({ skuCode: '', price: 0, currency: 'CNY', warningThreshold: 0 })}
                    >
                      {t('product.addSku')}
                    </Button>
                  </>
                )}
              </Form.List>
            </Form.Item>
          )}
          {editing && (
            <Typography.Paragraph type="secondary" className="text-muted">
              {t('product.editHint')}
            </Typography.Paragraph>
          )}
        </Form>
      </Modal>

      {/* 详情抽屉 */}
      <Drawer
        title={detail ? `${t('product.detail')} · ${detail.name}` : t('product.detail')}
        width={720}
        open={detailOpen}
        onClose={() => setDetailOpen(false)}
        destroyOnClose
      >
        {detailLoading ? (
          <div className="text-muted">{t('common.loading')}</div>
        ) : detail ? (
          <>
            <Descriptions column={2} size="small" bordered>
              <Descriptions.Item label={t('common.name')}>{detail.name}</Descriptions.Item>
              <Descriptions.Item label={t('product.category')}>{detail.categoryName || '—'}</Descriptions.Item>
              <Descriptions.Item label={t('product.brand')}>{detail.brand || '—'}</Descriptions.Item>
              <Descriptions.Item label={t('product.unit')}>{unitLabel(t, detail.unit)}</Descriptions.Item>
              <Descriptions.Item label={t('product.skuCount')}>{detail.skuCount}</Descriptions.Item>
              <Descriptions.Item label={t('product.totalStock')}>{detail.totalStock}</Descriptions.Item>
              <Descriptions.Item label={t('common.status')}>
                <Tag color={statusColor(detail.status)}>{statusLabel(t, detail.status)}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label={t('product.warehouses')}>
                {detail.warehouseNames?.length ? detail.warehouseNames.join('、') : '—'}
              </Descriptions.Item>
              {detail.description && (
                <Descriptions.Item label={t('product.description')} span={2}>
                  {detail.description}
                </Descriptions.Item>
              )}
            </Descriptions>

            <Divider orientation="left">{t('product.specs')}</Divider>
            <div className="spec-block">
              {detail.specs?.length ? (
                detail.specs.map((sp) => (
                  <div key={sp.id} className="spec-dim">
                    <Tag color="purple">{sp.name}</Tag>
                    <span className="spec-values">
                      {(sp.values || []).map((val) => (
                        <Tag key={val}>{val}</Tag>
                      ))}
                    </span>
                    <Popconfirm title={t('product.deleteSpecConfirm')} onConfirm={() => handleDeleteSpec(sp.id)}>
                      <Button size="small" type="link" danger icon={<DeleteOutlined />} />
                    </Popconfirm>
                  </div>
                ))
              ) : (
                <span className="text-muted">—</span>
              )}
              <Button size="small" type="link" icon={<PlusOutlined />} onClick={openAddSpec}>
                {t('product.addSpec')}
              </Button>
            </div>

            <Divider orientation="left">{t('product.skus')}</Divider>
            <Space style={{ marginBottom: 12 }}>
              <Button type="primary" size="small" icon={<PlusOutlined />} onClick={openAddSku}>
                {t('product.addSku')}
              </Button>
            </Space>
            <Table
              rowKey="id"
              size="small"
              columns={skuColumns}
              dataSource={detail.skus || []}
              pagination={false}
              locale={{ emptyText: <Empty description={t('product.atLeastOneSku')} /> }}
            />
          </>
        ) : (
          <Empty description={t('common.noData')} />
        )}
      </Drawer>

      {/* SKU 新增 / 编辑（详情内）—— 规格通过下拉从 SPU 已定义维度中选择 */}
      <Modal
        maskClosable={false}
        title={editingSku ? t('product.editSku') : t('product.addSku')}
        open={skuModalOpen}
        onOk={handleSkuSubmit}
        onCancel={() => setSkuModalOpen(false)}
        confirmLoading={skuSubmitting}
        destroyOnClose
        width={560}
      >
        <Form form={skuForm} layout="vertical" className="modal-form">
          <Form.Item name="skuCode" label={t('product.skuCode')} rules={[{ required: true, message: t('product.skuCodeRequired') }]}>
            <Input placeholder={t('product.skuCode')} />
          </Form.Item>
          <Form.Item name="price" label={t('product.skuPrice')}>
            <InputNumber min={0} precision={2} className="full-width" />
          </Form.Item>
          <Form.Item name="costPrice" label={t('product.skuCostPrice')}>
            <InputNumber min={0} precision={2} className="full-width" />
          </Form.Item>
          <Form.Item name="currency" label={t('product.skuCurrency')}>
            <Select options={currencyOptions} />
          </Form.Item>
          <Form.Item name="warningThreshold" label={t('product.skuWarning')}>
            <InputNumber min={0} precision={0} className="full-width" />
          </Form.Item>
          <Form.Item name="barcode" label={t('product.skuBarcode')}>
            <Input placeholder={t('product.skuBarcode')} />
          </Form.Item>
          <Form.Item name="status" label={t('product.skuStatus')}>
            <Select>
              {PRODUCT_STATUS.map((s) => (
                <Select.Option key={s.code} value={s.code}>
                  {t(s.labelKey)}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
          {/* 规格下拉：从 SPU 已定义维度中选取值（编辑时通过下拉选规格） */}
          {detail?.specs?.length ? (
            <Form.Item label={t('product.specs')}>
              {detail.specs.map((sp) => (
                <Form.Item
                  key={sp.id}
                  name={['specMap', sp.name]}
                  label={`${t('product.spec')}: ${sp.name}`}
                  style={{ marginBottom: 12 }}
                >
                  <Select
                    allowClear
                    placeholder={t('product.specValuePlaceholder')}
                    options={(sp.values || []).map((val) => ({ value: val, label: val }))}
                  />
                </Form.Item>
              ))}
            </Form.Item>
          ) : (
            <Typography.Paragraph type="secondary" className="text-muted">
              {t('product.noSpecYet')}
            </Typography.Paragraph>
          )}
        </Form>
      </Modal>

      {/* 规格新增（详情内新增规格维度） */}
      <Modal
        maskClosable={false}
        title={t('product.addSpec')}
        open={specModalOpen}
        onOk={handleSpecSubmit}
        onCancel={() => setSpecModalOpen(false)}
        confirmLoading={specSubmitting}
        destroyOnClose
      >
        <Form form={specForm} layout="vertical" className="modal-form">
          <Form.Item name="name" label={t('product.specName')} rules={[{ required: true, message: t('common.pleaseEnterName') }]}>
            <Input placeholder={t('product.specNamePlaceholder')} />
          </Form.Item>
          <Form.Item name="values" label={t('product.specValues')} rules={[{ required: true }]}>
            <Select mode="tags" placeholder={t('product.specValuesPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
