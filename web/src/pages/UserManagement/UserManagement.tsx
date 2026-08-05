import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Space, Modal, Form, Input, Select, message, Popconfirm, Tag, Card } from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import { getUserList, createUser, updateUser, deleteUser } from '@/api'
import type { SafeUser, CreateUserRequest, UpdateUserRequest, ListQuery } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import { buildOrder } from '@/utils/tableSort'
import dayjs from 'dayjs'
import './UserManagement.less'

const ROLE_LABEL: Record<string, string> = { admin: 'role.admin', manager: 'role.manager', staff: 'role.staff' }

export default function UserManagement() {
  const { t } = useTranslation()
  const [data, setData] = useState<SafeUser[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [query, setQuery] = useState<ListQuery & Record<string, unknown>>({ page: 1, size: 10 })
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<SafeUser | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getUserList(query)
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

  const roleOptions: SearchField['options'] = Object.entries(ROLE_LABEL).map(([value, key]) => ({
    value,
    label: t(key),
  }))

  const statusOptions: SearchField['options'] = [
    { label: t('common.enabled'), value: 1 },
    { label: t('common.disabled'), value: 0 },
  ]

  const fields: SearchField[] = [
    { name: 'username', label: t('common.username'), type: 'input', placeholder: t('common.username') },
    { name: 'name', label: t('common.personName'), type: 'input', placeholder: t('common.personName') },
    { name: 'role', label: t('common.role'), type: 'select', options: roleOptions },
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
    form.setFieldsValue({ status: 1, role: 'staff' })
    setModalOpen(true)
  }

  const openEdit = (r: SafeUser) => {
    setEditing(r)
    form.setFieldsValue({
      username: r.username,
      name: r.name,
      email: r.email,
      phone: r.phone,
      role: r.role,
      status: r.status,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    try {
      const v = await form.validateFields()
      setSubmitting(true)
      if (editing) {
        const data2: UpdateUserRequest = {
          name: v.name,
          email: v.email,
          phone: v.phone,
          role: v.role,
          status: v.status,
        }
        await updateUser(editing.id, data2)
        message.success(t('common.updated'))
      } else {
        const data2: CreateUserRequest = {
          username: v.username,
          password: v.password,
          name: v.name,
          email: v.email,
          phone: v.phone,
          role: v.role,
          status: v.status,
        }
        await createUser(data2)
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
      await deleteUser(id)
      message.success(t('common.deleted'))
      loadData()
    } catch {
      // 拦截器已处理
    }
  }

  const columns: ColumnsType<SafeUser> = [
    { title: t('common.id'), dataIndex: 'id', width: 70 },
    { title: t('common.username'), dataIndex: 'username', width: 120 },
    { title: t('common.personName'), dataIndex: 'name', width: 120 },
    { title: t('common.email'), dataIndex: 'email', width: 180 },
    { title: t('common.phone'), dataIndex: 'phone', width: 130 },
    {
      title: t('common.role'),
      dataIndex: 'role',
      width: 100,
      render: (r: string) => (
        <Tag color={r === 'admin' ? 'purple' : r === 'manager' ? 'blue' : 'default'}>{t(ROLE_LABEL[r] || r)}</Tag>
      ),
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
      render: (t2: string) => (t2 ? dayjs(t2).format('YYYY-MM-DD HH:mm:ss') : '-'),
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
    <div className="user-page">
      <div className="page-header">
        <h2 className="page-title">{t('menu.users')}</h2>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadData}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            {t('user.add')}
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
        title={editing ? t('user.edit') : t('user.add')}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" className="modal-form">
          <Form.Item
            name="username"
            label={t('user.loginUsername')}
            rules={[{ required: true, message: t('user.usernameRequired') }]}
          >
            <Input disabled={!!editing} placeholder={t('user.globallyUnique')} />
          </Form.Item>
          {!editing && (
            <Form.Item
              name="password"
              label={t('user.initialPassword')}
              rules={[{ required: true, min: 6, message: t('common.passwordMin6') }]}
            >
              <Input.Password placeholder={t('common.passwordMin6')} />
            </Form.Item>
          )}
          <Form.Item name="name" label={t('common.personName')} rules={[{ required: true, message: t('common.pleaseEnterPersonName') }]}>
            <Input />
          </Form.Item>
          <Form.Item
            name="email"
            label={t('common.email')}
            rules={[{ required: true, type: 'email', message: t('common.emailInvalid') }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="phone" label={t('common.phone')}>
            <Input />
          </Form.Item>
          <Form.Item name="role" label={t('common.role')} rules={[{ required: true, message: t('user.roleRequired') }]}>
            <Select>
              <Select.Option value="admin">{t('role.admin')}</Select.Option>
              <Select.Option value="manager">{t('role.manager')}</Select.Option>
              <Select.Option value="staff">{t('role.staff')}</Select.Option>
            </Select>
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
