import { useEffect, useState, useCallback } from 'react'
import {
  Table,
  Button,
  Space,
  Modal,
  Form,
  Input,
  Select,
  message,
  Popconfirm,
  Tag,
  Card,
} from 'antd'
import { PlusOutlined, ReloadOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import {
  getCustomerList,
  createCustomer,
  updateCustomer,
  deleteCustomer,
} from '@/api'
import type { Customer, CreateCustomerRequest, UpdateCustomerRequest, ListQuery } from '@/types'
import { SALES_REGIONS } from '@/types'
import dayjs from 'dayjs'

export default function Customer() {
  const [data, setData] = useState<Customer[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Customer | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getCustomerList(query)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [query])

  useEffect(() => {
    loadData()
  }, [loadData])

  const openAdd = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ status: 1 })
    setModalOpen(true)
  }

  const openEdit = (r: Customer) => {
    setEditing(r)
    form.setFieldsValue({
      name: r.name,
      code: r.code,
      contact: r.contact,
      phone: r.phone,
      email: r.email,
      address: r.address,
      region: r.region || undefined,
      remark: r.remark,
      status: r.status,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      if (editing) {
        const body: UpdateCustomerRequest = { ...v }
        await updateCustomer(editing.id, body)
        message.success('更新成功')
      } else {
        const body: CreateCustomerRequest = { ...v }
        await createCustomer(body)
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
      await deleteCustomer(id)
      message.success('删除成功')
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Customer> = [
    { title: 'ID', dataIndex: 'id', width: 70 },
    { title: '客户名称', dataIndex: 'name', width: 160 },
    { title: '客户编码', dataIndex: 'code', width: 120, render: (v: string) => v || '-' },
    { title: '联系人', dataIndex: 'contact', width: 100, render: (v: string) => v || '-' },
    { title: '电话', dataIndex: 'phone', width: 130, render: (v: string) => v || '-' },
    { title: '邮箱', dataIndex: 'email', width: 160, render: (v: string) => v || '-' },
    {
      title: '销售区域',
      dataIndex: 'region',
      width: 100,
      render: (v: string) => (v ? <Tag color="blue">{v}</Tag> : <Tag>不限</Tag>),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (s: number) => (s === 1 ? <Tag color="green">正常</Tag> : <Tag color="red">停用</Tag>),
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
      width: 140,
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
        <h2 style={{ margin: 0 }}>客户管理</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            新建客户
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
        title={editing ? '编辑客户' : '新建客户'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={560}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Space size="large" style={{ display: 'flex' }}>
            <Form.Item name="name" label="客户名称" rules={[{ required: true, message: '请输入客户名称' }]} style={{ flex: 1 }}>
              <Input placeholder="请输入客户名称" />
            </Form.Item>
            <Form.Item name="code" label="客户编码" style={{ flex: 1 }}>
              <Input placeholder="选填" />
            </Form.Item>
          </Space>
          <Space size="large" style={{ display: 'flex' }}>
            <Form.Item name="contact" label="联系人" style={{ flex: 1 }}>
              <Input placeholder="选填" />
            </Form.Item>
            <Form.Item name="phone" label="联系电话" style={{ flex: 1 }}>
              <Input placeholder="选填" />
            </Form.Item>
          </Space>
          <Form.Item name="email" label="邮箱">
            <Input placeholder="选填" />
          </Form.Item>
          <Form.Item name="address" label="地址">
            <Input placeholder="选填" />
          </Form.Item>
          <Space size="large" style={{ display: 'flex' }}>
            <Form.Item name="region" label="所属销售区域" style={{ flex: 1 }}>
              <Select
                allowClear
                placeholder="选填（可与仓库区域匹配）"
                options={SALES_REGIONS.map((r) => ({ value: r, label: r }))}
              />
            </Form.Item>
            <Form.Item name="status" label="状态" style={{ flex: 1 }} rules={[{ required: true }]}>
              <Select
                options={[
                  { value: 1, label: '正常' },
                  { value: 0, label: '停用' },
                ]}
              />
            </Form.Item>
          </Space>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
