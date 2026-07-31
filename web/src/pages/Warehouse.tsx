import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Space, Modal, Form, Input, Select, message, Popconfirm, Tag, Card } from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { getWarehouseList, createWarehouse, updateWarehouse, deleteWarehouse } from '@/api'
import type { Warehouse, CreateWarehouseRequest, UpdateWarehouseRequest, ListQuery } from '@/types'
import { SALES_REGIONS } from '@/types'
import dayjs from 'dayjs'

export default function Warehouse() {
  const [data, setData] = useState<Warehouse[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Warehouse | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getWarehouseList(query)
      setData(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      // 拦截器已处理错误提示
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

  const openEdit = (record: Warehouse) => {
    setEditing(record)
    form.setFieldsValue({
      name: record.name,
      code: record.code,
      location: record.location,
      contact: record.contact,
      salesRegions: record.salesRegions ? record.salesRegions.split(',') : [],
      status: record.status,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      const regions = Array.isArray(v.salesRegions) ? v.salesRegions.join(',') : (v.salesRegions || '')
      if (editing) {
        const data2: UpdateWarehouseRequest = {
          name: v.name,
          code: v.code,
          location: v.location,
          contact: v.contact,
          salesRegions: regions,
          status: v.status,
        }
        await updateWarehouse(editing.id, data2)
        message.success('更新成功')
      } else {
        const data2: CreateWarehouseRequest = {
          name: v.name,
          code: v.code,
          location: v.location,
          contact: v.contact,
          salesRegions: regions,
          status: v.status,
        }
        await createWarehouse(data2)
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
      await deleteWarehouse(id)
      message.success('删除成功')
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Warehouse> = [
    { title: 'ID', dataIndex: 'id', width: 80 },
    { title: '名称', dataIndex: 'name', width: 140 },
    { title: '编码', dataIndex: 'code', width: 120 },
    { title: '位置', dataIndex: 'location', width: 160 },
    { title: '联系人', dataIndex: 'contact', width: 120 },
    {
      title: '销售区域',
      dataIndex: 'salesRegions',
      width: 160,
      render: (v: string) => (v ? v.split(',').map((r) => <Tag key={r}>{r}</Tag>) : <Tag>不限</Tag>),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (s: number) => (s === 1 ? <Tag color="green">启用</Tag> : <Tag color="red">停用</Tag>),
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
        <h2 style={{ margin: 0 }}>仓库管理</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            新增仓库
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
        title={editing ? '编辑仓库' : '新增仓库'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="仓库名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input placeholder="如：杭州主仓" />
          </Form.Item>
          <Form.Item name="code" label="编码">
            <Input placeholder="选填" />
          </Form.Item>
          <Form.Item name="location" label="位置">
            <Input placeholder="选填" />
          </Form.Item>
          <Form.Item name="contact" label="联系人">
            <Input placeholder="选填" />
          </Form.Item>
          <Form.Item name="salesRegions" label="销售区域限制" tooltip="逗号分隔，如：华东,华南；留空表示不限区域">
            <Select
              mode="multiple"
              allowClear
              placeholder="选填，不选=不限区域"
              options={SALES_REGIONS.map((r) => ({ value: r, label: r }))}
            />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select>
              <Select.Option value={1}>启用</Select.Option>
              <Select.Option value={0}>停用</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
