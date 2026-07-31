import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Space, Modal, Form, Input, InputNumber, Select, message, Popconfirm, Tag, Card } from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { getCategoryList, createCategory, updateCategory, deleteCategory } from '@/api'
import type { Category, CreateCategoryRequest, UpdateCategoryRequest, ListQuery } from '@/types'
import { useTranslation } from '@/i18n'
import dayjs from 'dayjs'
import './Category.less'

export default function Category() {
  const { t } = useTranslation()
  const [data, setData] = useState<Category[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Category | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getCategoryList(query)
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
    form.setFieldsValue({ status: 1, sort: 0, parentId: 0 })
    setModalOpen(true)
  }

  const openEdit = (r: Category) => {
    setEditing(r)
    form.setFieldsValue({
      name: r.name,
      parentId: r.parentId,
      sort: r.sort,
      status: r.status,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      if (editing) {
        const data2: UpdateCategoryRequest = {
          name: v.name,
          parentId: v.parentId,
          sort: v.sort,
          status: v.status,
        }
        await updateCategory(editing.id, data2)
        message.success(t('common.updated'))
      } else {
        const data2: CreateCategoryRequest = {
          name: v.name,
          parentId: v.parentId,
          sort: v.sort,
          status: v.status,
        }
        await createCategory(data2)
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
      await deleteCategory(id)
      message.success(t('common.deleted'))
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<Category> = [
    { title: t('common.id'), dataIndex: 'id', width: 80 },
    { title: t('category.name'), dataIndex: 'name', width: 180 },
    { title: t('category.sort'), dataIndex: 'sort', width: 80 },
    {
      title: t('common.status'),
      dataIndex: 'status',
      width: 90,
      render: (s: number) => (s === 1 ? <Tag color="green">{t('common.enabled')}</Tag> : <Tag color="red">{t('common.disabled')}</Tag>),
    },
    {
      title: t('common.createdAt'),
      dataIndex: 'createdAt',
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
    <div className="category-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.categories')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            {t('category.add')}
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
            showTotal: (total) => t('common.totalItems', { total }),
            onChange: (p, s) => setQuery({ page: p, size: s }),
          }}
        />
      </Card>
      <Modal
        title={editing ? t('category.edit') : t('category.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <Form.Item name="name" label={t('category.name')} rules={[{ required: true, message: t('common.pleaseEnterName') }]}>
            <Input placeholder={t('category.namePlaceholder')} />
          </Form.Item>
          <Form.Item name="parentId" label={t('category.parentId')} tooltip={t('category.parentIdTooltip')}>
            <InputNumber min={0} precision={0} className="full-width" />
          </Form.Item>
          <Form.Item name="sort" label={t('category.sort')}>
            <InputNumber min={0} precision={0} className="full-width" />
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
