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
  Typography,
} from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { getProductList, createProduct, updateProduct, deleteProduct, getCategoryList, getWarehouseList } from '@/api'
import type { Product, Category, Warehouse, CreateProductRequest, UpdateProductRequest, ListQuery } from '@/types'
import dayjs from 'dayjs'

export default function Product() {
  const [data, setData] = useState<Product[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [categories, setCategories] = useState<Category[]>([])
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [form] = Form.useForm()

  const loadCategories = useCallback(async () => {
    try {
      const res = await getCategoryList({ page: 1, size: 100 })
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

  const openAdd = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ status: 1, price: 0, warningThreshold: 0, categoryId: undefined, warehouseIds: [] })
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
        warningThreshold: v.warningThreshold,
        description: v.description,
        status: v.status,
      }
      if (editing) {
        const data2: UpdateProductRequest = { ...base }
        await updateProduct(editing.id, data2)
        message.success('更新成功')
      } else {
        const data2: CreateProductRequest = { ...base }
        await createProduct(data2)
        message.success('创建成功')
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
      message.success('删除成功')
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Product> = [
    { title: 'ID', dataIndex: 'id', width: 70 },
    { title: 'SKU', dataIndex: 'sku', width: 120 },
    { title: '名称', dataIndex: 'name', width: 160 },
    { title: '目录', dataIndex: 'categoryName', width: 110 },
    { title: '单位', dataIndex: 'unit', width: 70 },
    { title: '单价', dataIndex: 'price', width: 100, render: (v: number) => `¥${v.toFixed(2)}` },
    {
      title: '安全库存',
      dataIndex: 'warningThreshold',
      width: 110,
      render: (v: number, r: Product) => {
        if (!v || v <= 0) return <Typography.Text type="secondary">未设置</Typography.Text>
        const low = r.totalStock < v
        return (
          <span>
            {v}
            {low && (
              <Tag color="red" style={{ marginLeft: 4 }}>
                预警
              </Tag>
            )}
          </span>
        )
      },
    },
    { title: '总库存', dataIndex: 'totalStock', width: 90 },
    {
      title: '归属仓库',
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
          <span style={{ color: '#999' }}>—</span>
        ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (s: number) => (s === 1 ? <Tag color="green">在售</Tag> : <Tag color="red">下架</Tag>),
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      width: 170,
      render: (t: string) => (t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 130,
      render: (_, r) => (
        <Space size="small">
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>
            编辑
          </Button>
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
        <h2 style={{ margin: 0 }}>商品管理</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            新增商品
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
        title={editing ? '编辑商品' : '新增商品'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="商品名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input placeholder="如：无线鼠标" />
          </Form.Item>
          <Form.Item name="sku" label="SKU">
            <Input placeholder="选填" />
          </Form.Item>
          <Form.Item name="categoryId" label="商品目录">
            <Select
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder="选择目录（选填）"
              options={categories.map((c) => ({ value: c.id, label: c.name }))}
            />
          </Form.Item>
          <Form.Item name="warehouseIds" label="归属仓库">
            <Select
              mode="multiple"
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder="选择商品归属的仓库（建商品时即建立关联）"
              options={warehouses.map((w) => ({ value: w.id, label: w.name }))}
            />
          </Form.Item>
          <Form.Item name="unit" label="单位">
            <Input placeholder="个/箱/kg" />
          </Form.Item>
          <Form.Item name="price" label="单价">
            <InputNumber min={0} precision={2} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item
            name="warningThreshold"
            label="安全库存阈值"
            tooltip="可用库存低于此值时在仪表盘触发库存预警；设 0 表示不预警"
          >
            <InputNumber min={0} precision={0} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select>
              <Select.Option value={1}>在售</Select.Option>
              <Select.Option value={0}>下架</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
