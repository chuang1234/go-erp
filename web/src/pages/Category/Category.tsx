import { useEffect, useState, useCallback, useMemo } from 'react'
import { Table, Button, Space, Modal, Form, Input, InputNumber, TreeSelect, Select, message, Popconfirm, Tag, Card } from 'antd'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { getCategoryList, createCategory, updateCategory, deleteCategory } from '@/api'
import type { Category, CreateCategoryRequest, UpdateCategoryRequest } from '@/types'
import { useTranslation } from '@/i18n'
import { SearchForm } from '@/components/SearchForm'
import type { SearchField } from '@/components/SearchForm'
import dayjs from 'dayjs'
import isSameOrAfter from 'dayjs/plugin/isSameOrAfter'
import isSameOrBefore from 'dayjs/plugin/isSameOrBefore'
import './Category.less'

dayjs.extend(isSameOrAfter)
dayjs.extend(isSameOrBefore)

interface CatNode extends Category {
  children?: CatNode[]
}

interface ParentOption {
  title: string
  value: number
  key: number
  children?: ParentOption[]
}

// 将扁平的分类列表构造成多级树（按 parentId 挂接，并按 sort/ID 排序）。
function buildTree(list: Category[]): CatNode[] {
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

// 转为 TreeSelect 的 treeData；excludeId 用于编辑时排除自身及其子孙，避免成环。
function toParentOptions(nodes: CatNode[], excludeId?: number): ParentOption[] {
  return nodes
    .filter((n) => n.id !== excludeId)
    .map((n) => ({
      title: n.name,
      value: n.id,
      key: n.id,
      children: n.children ? toParentOptions(n.children, excludeId) : undefined,
    }))
}

export default function Category() {
  const { t } = useTranslation()
  const [allList, setAllList] = useState<Category[]>([])
  const [loading, setLoading] = useState(false)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Category | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()
  const [filters, setFilters] = useState<Record<string, unknown>>({})

  const statusOptions: SearchField['options'] = [
    { label: t('common.enabled'), value: 'enabled' },
    { label: t('common.disabled'), value: 'disabled' },
  ]

  const fields: SearchField[] = [
    { name: 'name', label: t('category.name'), type: 'input', placeholder: t('category.namePlaceholder') },
    { name: 'status', label: t('common.status'), type: 'select', options: statusOptions },
    { name: 'createdAt', label: t('common.createdAt'), type: 'dateRange' },
    { name: 'updatedAt', label: t('common.updatedAt'), type: 'dateRange' },
  ]

  const handleSearch = (values: Record<string, unknown>) => {
    setFilters(values)
  }

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      // 一次性拉取全部分类（分类数量有限），用于构建树形与父级下拉
      const res = await getCategoryList({ page: 1, size: 1000 })
      setAllList(res.data.list || [])
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadData()
  }, [loadData])

  const filteredList = useMemo(() => {
    const name = filters.name as string | undefined
    const status = filters.status as string | undefined
    const createdAtStart = filters.createdAtStart as string | undefined
    const createdAtEnd = filters.createdAtEnd as string | undefined
    const updatedAtStart = filters.updatedAtStart as string | undefined
    const updatedAtEnd = filters.updatedAtEnd as string | undefined
    return allList.filter((c) => {
      if (name && !c.name.includes(name)) return false
      if (status !== undefined && c.status !== status) return false
      if (createdAtStart && !dayjs(c.createdAt).isSameOrAfter(dayjs(createdAtStart), 'day')) return false
      if (createdAtEnd && !dayjs(c.createdAt).isSameOrBefore(dayjs(createdAtEnd), 'day')) return false
      if (updatedAtStart && !dayjs(c.updatedAt).isSameOrAfter(dayjs(updatedAtStart), 'day')) return false
      if (updatedAtEnd && !dayjs(c.updatedAt).isSameOrBefore(dayjs(updatedAtEnd), 'day')) return false
      return true
    })
  }, [allList, filters])

  const treeData = useMemo(() => buildTree(filteredList), [filteredList])
  const parentOptions = useMemo<ParentOption[]>(
    () => [{ title: t('category.parentTopLevel'), value: 0, key: 0 }, ...toParentOptions(treeData, editing?.id)],
    [treeData, editing, t],
  )

  const openAdd = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ status: 'enabled', sort: 0, parentId: 0 })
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
      const payload = {
        name: v.name,
        parentId: v.parentId || 0,
        sort: v.sort,
        status: v.status,
      }
      if (editing) {
        const data2: UpdateCategoryRequest = payload
        await updateCategory(editing.id, data2)
        message.success(t('common.updated'))
      } else {
        const data2: CreateCategoryRequest = payload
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
    { title: t('category.name'), dataIndex: 'name', width: 220 },
    { title: t('common.id'), dataIndex: 'id', width: 80 },
    { title: t('category.sort'), dataIndex: 'sort', width: 80 },
    {
      title: t('common.status'),
      dataIndex: 'status',
      width: 90,
      render: (s: string) => (s === 'enabled' ? <Tag color="green">{t('common.enabled')}</Tag> : <Tag color="red">{t('common.disabled')}</Tag>),
    },
    {
      title: t('common.createdAt'),
      dataIndex: 'createdAt',
      key: 'createdAt',
      sorter: (a: Category, b: Category) => dayjs(a.createdAt).valueOf() - dayjs(b.createdAt).valueOf(),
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
      <SearchForm fields={fields} onSearch={handleSearch} loading={loading} />
      <Card>
        <Table
          rowKey="id"
          columns={columns}
          dataSource={treeData}
          loading={loading}
          pagination={false}
          expandable={{ defaultExpandAllRows: true }}
        />
      </Card>
      <Modal
        maskClosable={false}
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
            <TreeSelect
              treeData={parentOptions}
              treeDefaultExpandAll
              allowClear
              placeholder={t('category.parentPlaceholder')}
              className="full-width"
            />
          </Form.Item>
          <Form.Item name="sort" label={t('category.sort')}>
            <InputNumber min={0} precision={0} className="full-width" />
          </Form.Item>
          <Form.Item name="status" label={t('common.status')}>
            <Select>
              <Select.Option value="enabled">{t('common.enabled')}</Select.Option>
              <Select.Option value="disabled">{t('common.disabled')}</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
