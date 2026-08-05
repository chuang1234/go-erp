import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Space, Modal, Form, Input, Select, message, Popconfirm, Tag, Card } from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import { getWarehouseList, createWarehouse, updateWarehouse, deleteWarehouse } from '@/api'
import type { Warehouse, CreateWarehouseRequest, UpdateWarehouseRequest, ListQuery } from '@/types'
import { SALES_REGIONS } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { buildOrder } from '@/utils/tableSort'
import dayjs from 'dayjs'
import './Warehouse.less'

export default function Warehouse() {
  const { t } = useTranslation()
  const [data, setData] = useState<Warehouse[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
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

  const statusOptions: SearchField['options'] = [
    { label: t('common.enabled'), value: 1 },
    { label: t('common.disabled'), value: 0 },
  ]

  const fields: SearchField[] = [
    { name: 'name', label: t('common.name'), type: 'input', placeholder: t('warehouse.namePlaceholder') },
    { name: 'status', label: t('common.status'), type: 'select', options: statusOptions },
    {
      name: 'region',
      label: t('common.salesRegion'),
      type: 'select',
      options: SALES_REGIONS.map((r) => ({ label: r, value: r })),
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
        message.success(t('common.updated'))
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
      await deleteWarehouse(id)
      message.success(t('common.deleted'))
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Warehouse> = [
    { title: t('common.id'), dataIndex: 'id', width: 80 },
    { title: t('common.name'), dataIndex: 'name', width: 140 },
    { title: t('common.code'), dataIndex: 'code', width: 120 },
    { title: t('warehouse.location'), dataIndex: 'location', width: 160 },
    { title: t('common.contact'), dataIndex: 'contact', width: 120 },
    {
      title: t('common.salesRegion'),
      dataIndex: 'salesRegions',
      width: 160,
      render: (v: string) => (v ? v.split(',').map((r) => <Tag key={r}>{r}</Tag>) : <Tag>{t('common.unlimited')}</Tag>),
    },
    {
      title: t('common.status'),
      dataIndex: 'status',
      width: 90,
      render: (s: number) => (s === 1 ? <Tag color="green">{t('common.enabled')}</Tag> : <Tag color="red">{t('common.disabled')}</Tag>),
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
    <div className="warehouse-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.warehouses')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            {t('warehouse.add')}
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
        title={editing ? t('warehouse.edit') : t('warehouse.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <Form.Item name="name" label={t('warehouse.name')} rules={[{ required: true, message: t('warehouse.pleaseEnterName') }]}>
            <Input placeholder={t('warehouse.namePlaceholder')} />
          </Form.Item>
          <Form.Item name="code" label={t('common.code')}>
            <Input placeholder={t('common.optional')} />
          </Form.Item>
          <Form.Item name="location" label={t('warehouse.location')}>
            <Input placeholder={t('common.optional')} />
          </Form.Item>
          <Form.Item name="contact" label={t('common.contact')}>
            <Input placeholder={t('common.optional')} />
          </Form.Item>
          <Form.Item name="salesRegions" label={t('warehouse.salesRegionRestriction')} tooltip={t('warehouse.regionTooltip')}>
            <Select
              mode="multiple"
              allowClear
              placeholder={t('warehouse.regionPlaceholder')}
              options={SALES_REGIONS.map((r) => ({ value: r, label: r }))}
            />
          </Form.Item>
          <Form.Item name="status" label={t('common.status')}>
            <Select>
              <Select.Option value={1}>{t('common.enabled')}</Select.Option>
              <Select.Option value={0}>{t('common.disabled')}</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
