import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Space, Modal, Form, Input, Select, message, Popconfirm, Tag, Card } from 'antd'
import { PlusOutlined, ReloadOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import { getCustomerList, createCustomer, updateCustomer, deleteCustomer } from '@/api'
import type { Customer, CreateCustomerRequest, UpdateCustomerRequest, ListQuery } from '@/types'
import { SALES_REGIONS } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { buildOrder } from '@/utils/tableSort'
import dayjs from 'dayjs'
import './Customer.less'

export default function Customer() {
  const { t } = useTranslation()
  const [data, setData] = useState<Customer[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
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

  const statusOptions: SearchField['options'] = [
    { label: t('common.normal'), value: 1 },
    { label: t('common.disabled'), value: 0 },
  ]

  const fields: SearchField[] = [
    { name: 'name', label: t('customer.name'), type: 'input', placeholder: t('customer.name') },
    { name: 'code', label: t('customer.code'), type: 'input', placeholder: t('customer.code') },
    {
      name: 'region',
      label: t('customer.salesRegion'),
      type: 'select',
      options: SALES_REGIONS.map((r) => ({ label: r, value: r })),
    },
    { name: 'status', label: t('common.status'), type: 'select', options: statusOptions },
    { name: 'createdAt', label: t('common.createdAt'), type: 'dateRange' },
    { name: 'updatedAt', label: t('common.updatedAt'), type: 'dateRange' },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setQuery((prev) => ({ page: 1, size: prev.size, ...values }))
  }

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
        message.success(t('common.updated'))
      } else {
        const body: CreateCustomerRequest = { ...v }
        await createCustomer(body)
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
      await deleteCustomer(id)
      message.success(t('common.deleted'))
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Customer> = [
    { title: t('common.id'), dataIndex: 'id', width: 70 },
    { title: t('customer.name'), dataIndex: 'name', width: 160 },
    { title: t('customer.code'), dataIndex: 'code', width: 120, render: (v: string) => v || '-' },
    { title: t('common.contact'), dataIndex: 'contact', width: 100, render: (v: string) => v || '-' },
    { title: t('common.phone'), dataIndex: 'phone', width: 130, render: (v: string) => v || '-' },
    { title: t('common.email'), dataIndex: 'email', width: 160, render: (v: string) => v || '-' },
    {
      title: t('common.salesRegion'),
      dataIndex: 'region',
      width: 100,
      render: (v: string) => (v ? <Tag color="blue">{v}</Tag> : <Tag>{t('common.unlimited')}</Tag>),
    },
    {
      title: t('common.status'),
      dataIndex: 'status',
      width: 90,
      render: (s: number) => (s === 1 ? <Tag color="green">{t('common.normal')}</Tag> : <Tag color="red">{t('common.disabled')}</Tag>),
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
      width: 140,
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
    <div className="customer-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.customers')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            {t('customer.add')}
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
        title={editing ? t('customer.edit') : t('customer.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={560}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <div className="form-row">
            <Form.Item name="name" label={t('customer.name')} rules={[{ required: true, message: t('customer.nameRequired') }]}>
              <Input placeholder={t('customer.nameRequired')} />
            </Form.Item>
            <Form.Item name="code" label={t('customer.code')}>
              <Input placeholder={t('common.optional')} />
            </Form.Item>
          </div>
          <div className="form-row">
            <Form.Item name="contact" label={t('common.contact')}>
              <Input placeholder={t('common.optional')} />
            </Form.Item>
            <Form.Item name="phone" label={t('customer.contactPhone')}>
              <Input placeholder={t('common.optional')} />
            </Form.Item>
          </div>
          <Form.Item name="email" label={t('common.email')}>
            <Input placeholder={t('common.optional')} />
          </Form.Item>
          <Form.Item name="address" label={t('common.address')}>
            <Input placeholder={t('common.optional')} />
          </Form.Item>
          <div className="form-row">
            <Form.Item name="region" label={t('customer.salesRegion')}>
              <Select
                allowClear
                placeholder={t('customer.regionPlaceholder')}
                options={SALES_REGIONS.map((r) => ({ value: r, label: r }))}
              />
            </Form.Item>
            <Form.Item name="status" label={t('common.status')} rules={[{ required: true }]}>
              <Select
                options={[
                  { value: 1, label: t('common.normal') },
                  { value: 0, label: t('common.disabled') },
                ]}
              />
            </Form.Item>
          </div>
          <Form.Item name="remark" label={t('common.remark')}>
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
