import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Table,
  Button,
  Modal,
  Form,
  Select,
  Input,
  InputNumber,
  Radio,
  Tag,
  Space,
  Card,
  Row,
  Col,
  Statistic,
  Progress,
  Switch,
  message,
  Popconfirm,
  Descriptions,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  PlusOutlined,
  ReloadOutlined,
  DeleteOutlined,
  DownloadOutlined,
  CheckOutlined,
  SaveOutlined,
  StopOutlined,
  AuditOutlined,
} from '@ant-design/icons'
import {
  getStocktakeList,
  getStocktakeSummary,
  getStocktake,
  createStocktake,
  deleteStocktake,
  addStocktakeItem,
  batchRecordStocktake,
  completeStocktake,
  cancelStocktake,
  exportStocktake,
  getWarehouseList,
  getProductList,
} from '@/api'
import type {
  Stocktake as StocktakeType,
  StocktakeItem,
  StocktakeDetail,
  StocktakeSummary,
  Warehouse,
  Product,
} from '@/types'
import { STOCKTAKE_STATUS } from '@/types'
import { useTranslation } from '@/i18n'
import './Stocktake.less'

export default function Stocktake() {
  const { t } = useTranslation()

  const [list, setList] = useState<StocktakeType[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(10)
  const [loading, setLoading] = useState(false)
  const [summary, setSummary] = useState<StocktakeSummary | null>(null)

  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [products, setProducts] = useState<Product[]>([])

  // 筛选
  const [filterWarehouse, setFilterWarehouse] = useState<number | undefined>()
  const [filterStatus, setFilterStatus] = useState<string | undefined>()

  // 新建
  const [createOpen, setCreateOpen] = useState(false)
  const [createForm] = Form.useForm()
  const scope = Form.useWatch('scope', createForm)

  // 详情 / 录入
  const [detail, setDetail] = useState<StocktakeDetail | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [detailLoading, setDetailLoading] = useState(false)
  const [drafts, setDrafts] = useState<Record<number, number>>({}) // itemId -> 实盘数（未提交）
  const [onlyDiff, setOnlyDiff] = useState(false)

  // 补录商品
  const [addOpen, setAddOpen] = useState(false)
  const [addForm] = Form.useForm()

  const statusOptions = useMemo(
    () => Object.entries(STOCKTAKE_STATUS).map(([value, v]) => ({ value, label: t(v.text) })),
    [t],
  )

  const fetchList = useCallback(async () => {
    setLoading(true)
    try {
      const res = await getStocktakeList({
        page,
        size,
        warehouseId: filterWarehouse,
        status: filterStatus,
      })
      setList(res.data.list || [])
      setTotal(res.data.total || 0)
    } finally {
      setLoading(false)
    }
  }, [page, size, filterWarehouse, filterStatus])

  const fetchSummary = useCallback(async () => {
    const res = await getStocktakeSummary()
    setSummary(res.data)
  }, [])

  useEffect(() => {
    fetchList()
  }, [fetchList])

  useEffect(() => {
    fetchSummary()
    getWarehouseList({ page: 1, size: 100 }).then((r) => setWarehouses(r.data.list || []))
    getProductList({ page: 1, size: 100 }).then((r) => setProducts(r.data.list || []))
  }, [fetchSummary])

  const refreshAll = () => {
    fetchList()
    fetchSummary()
  }

  // ---------- 新建 ----------
  const openCreate = () => {
    createForm.setFieldsValue({ scope: 'all', warehouseId: undefined, productIds: [], remark: '' })
    setCreateOpen(true)
  }

  const submitCreate = async () => {
    const v = await createForm.validateFields()
    const res = await createStocktake({
      warehouseId: v.warehouseId,
      productIds: v.scope === 'partial' ? v.productIds : undefined,
      remark: v.remark,
    })
    message.success(t('stocktake.createSuccess'))
    setCreateOpen(false)
    refreshAll()
    openDetail(res.data.id)
  }

  // ---------- 详情 ----------
  const openDetail = async (id: number) => {
    setDetailLoading(true)
    setDetailOpen(true)
    try {
      const res = await getStocktake(id)
      setDetail(res.data)
      setDrafts({})
      setOnlyDiff(false)
    } finally {
      setDetailLoading(false)
    }
  }

  const reloadDetail = async () => {
    if (!detail) return
    const res = await getStocktake(detail.id)
    setDetail(res.data)
    setDrafts({})
  }

  const editable = detail ? detail.status === 'draft' || detail.status === 'counting' : false

  const saveCounts = async () => {
    if (!detail) return
    const items = Object.entries(drafts).map(([itemId, physicalQty]) => ({
      itemId: Number(itemId),
      physicalQty,
    }))
    if (items.length === 0) {
      message.info(t('stocktake.noChange'))
      return
    }
    await batchRecordStocktake(detail.id, { items })
    message.success(t('stocktake.recordSuccess'))
    await reloadDetail()
    refreshAll()
  }

  const doComplete = async () => {
    if (!detail) return
    const pending = detail.items.filter((i) => !i.counted && drafts[i.id] === undefined).length
    if (pending > 0) {
      message.warning(t('stocktake.uncountedTip', { n: pending }))
      return
    }
    // 先保存未提交的实盘数，再完成
    if (Object.keys(drafts).length > 0) await saveCounts()
    await completeStocktake(detail.id)
    message.success(t('stocktake.completeSuccess'))
    await reloadDetail()
    refreshAll()
  }

  const doCancel = async (id: number) => {
    await cancelStocktake(id)
    message.success(t('stocktake.cancelSuccess'))
    if (detail?.id === id) await reloadDetail()
    refreshAll()
  }

  const doDelete = async (id: number) => {
    await deleteStocktake(id)
    message.success(t('stocktake.deleteSuccess'))
    if (detail?.id === id) setDetailOpen(false)
    refreshAll()
  }

  const submitAddItem = async () => {
    if (!detail) return
    const v = await addForm.validateFields()
    await addStocktakeItem(detail.id, { productId: v.productId, remark: v.remark })
    setAddOpen(false)
    await reloadDetail()
    refreshAll()
  }

  // ---------- 列定义 ----------
  const columns: ColumnsType<StocktakeType> = [
    { title: t('stocktake.code'), dataIndex: 'code', width: 190 },
    { title: t('stocktake.warehouse'), dataIndex: 'warehouseName', width: 130 },
    {
      title: t('stocktake.status'),
      dataIndex: 'status',
      width: 110,
      render: (s: string) => {
        const meta = STOCKTAKE_STATUS[s]
        return meta ? <Tag color={meta.color}>{t(meta.text)}</Tag> : <Tag>{s}</Tag>
      },
    },
    {
      title: t('stocktake.progress'),
      width: 160,
      render: (_, r) => (
        <Progress
          percent={r.totalItems ? Math.round((r.countedItems / r.totalItems) * 100) : 0}
          size="small"
          format={() => `${r.countedItems}/${r.totalItems}`}
        />
      ),
    },
    {
      title: t('stocktake.profitQty'),
      dataIndex: 'profitQty',
      width: 90,
      render: (v: number) => (v > 0 ? <span className="qty-profit">+{v}</span> : v),
    },
    {
      title: t('stocktake.lossQty'),
      dataIndex: 'lossQty',
      width: 90,
      render: (v: number) => (v > 0 ? <span className="qty-loss">-{v}</span> : v),
    },
    { title: t('stocktake.operator'), dataIndex: 'operatorName', width: 110 },
    { title: t('stocktake.createdAt'), dataIndex: 'createdAt', width: 170 },
    {
      title: t('common.actions'),
      fixed: 'right',
      width: 260,
      render: (_, r) => (
        <Space size={4} wrap>
          <Button type="link" size="small" icon={<AuditOutlined />} onClick={() => openDetail(r.id)}>
            {t('stocktake.viewDetail')}
          </Button>
          <Button
            type="link"
            size="small"
            icon={<DownloadOutlined />}
            onClick={() => exportStocktake(r.id, r.code)}
          >
            {t('stocktake.export')}
          </Button>
          {(r.status === 'draft' || r.status === 'counting') && (
            <Popconfirm title={t('stocktake.confirmCancel')} onConfirm={() => doCancel(r.id)}>
              <Button type="link" size="small" icon={<StopOutlined />}>
                {t('stocktake.cancel')}
              </Button>
            </Popconfirm>
          )}
          {r.status !== 'completed' && (
            <Popconfirm title={t('stocktake.confirmDelete')} onConfirm={() => doDelete(r.id)}>
              <Button type="link" size="small" danger icon={<DeleteOutlined />}>
                {t('common.delete')}
              </Button>
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ]

  const itemColumns: ColumnsType<StocktakeItem> = [
    { title: t('stocktake.sku'), dataIndex: 'productSku', width: 120 },
    { title: t('stocktake.product'), dataIndex: 'productName' },
    { title: t('stocktake.bookQty'), dataIndex: 'bookQty', width: 100 },
    {
      title: t('stocktake.physicalQty'),
      dataIndex: 'physicalQty',
      width: 130,
      render: (v: number, r) =>
        editable ? (
          <InputNumber
            min={0}
            value={drafts[r.id] ?? (r.counted ? v : undefined)}
            onChange={(val) =>
              setDrafts((d) => ({ ...d, [r.id]: typeof val === 'number' ? val : 0 }))
            }
            className="full-width"
          />
        ) : (
          v
        ),
    },
    {
      title: t('stocktake.diffQty'),
      width: 100,
      render: (_, r) => {
        const phy = drafts[r.id] ?? (r.counted ? r.physicalQty : undefined)
        if (phy === undefined) return '-'
        const diff = phy - r.bookQty
        if (diff > 0) return <span className="qty-profit">+{diff}</span>
        if (diff < 0) return <span className="qty-loss">{diff}</span>
        return 0
      },
    },
    {
      title: t('stocktake.counted'),
      dataIndex: 'counted',
      width: 90,
      render: (v: boolean) =>
        v ? (
          <Tag color="green">{t('stocktake.counted')}</Tag>
        ) : (
          <Tag>{t('stocktake.uncounted')}</Tag>
        ),
    },
    { title: t('stocktake.itemRemark'), dataIndex: 'remark', ellipsis: true },
  ]

  const visibleItems = useMemo(() => {
    if (!detail) return []
    if (!onlyDiff) return detail.items
    return detail.items.filter((i) => {
      const phy = drafts[i.id] ?? (i.counted ? i.physicalQty : undefined)
      return phy !== undefined && phy - i.bookQty !== 0
    })
  }, [detail, onlyDiff, drafts])

  return (
    <div className="stocktake-page">
      <div className="page-header">
        <h2 className="page-title">{t('stocktake.title')}</h2>
        <Space wrap>
          <Select
            allowClear
            placeholder={t('stocktake.warehouse')}
            className="filter-select"
            value={filterWarehouse}
            onChange={(v) => {
              setPage(1)
              setFilterWarehouse(v)
            }}
            options={warehouses.map((w) => ({ value: w.id, label: w.name }))}
          />
          <Select
            allowClear
            placeholder={t('stocktake.status')}
            className="filter-select"
            value={filterStatus}
            onChange={(v) => {
              setPage(1)
              setFilterStatus(v)
            }}
            options={statusOptions}
          />
          <Button icon={<ReloadOutlined />} onClick={refreshAll}>
            {t('common.refresh')}
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            {t('stocktake.create')}
          </Button>
        </Space>
      </div>

      <Row gutter={16} className="stocktake-summary">
        <Col xs={12} sm={8} lg={4}>
          <Card><Statistic title={t('stocktake.summaryDraft')} value={summary?.draftCount ?? 0} /></Card>
        </Col>
        <Col xs={12} sm={8} lg={5}>
          <Card><Statistic title={t('stocktake.summaryCounting')} value={summary?.countingCount ?? 0} /></Card>
        </Col>
        <Col xs={12} sm={8} lg={5}>
          <Card><Statistic title={t('stocktake.summaryCompleted')} value={summary?.completedCount ?? 0} /></Card>
        </Col>
        <Col xs={12} sm={12} lg={5}>
          <Card>
            <Statistic
              title={t('stocktake.summaryProfit')}
              value={summary?.totalProfitQty ?? 0}
              valueStyle={{ color: '#cf1322' }}
            />
          </Card>
        </Col>
        <Col xs={12} sm={12} lg={5}>
          <Card>
            <Statistic
              title={t('stocktake.summaryLoss')}
              value={summary?.totalLossQty ?? 0}
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
      </Row>

      <Table
        rowKey="id"
        loading={loading}
        columns={columns}
        dataSource={list}
        scroll={{ x: 1200 }}
        pagination={{
          current: page,
          pageSize: size,
          total,
          showSizeChanger: true,
          onChange: (p, s) => {
            setPage(p)
            setSize(s)
          },
        }}
      />

      {/* 新建盘点单 */}
      <Modal
        title={t('stocktake.create')}
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        onOk={submitCreate}
        destroyOnClose
      >
        <Form form={createForm} layout="vertical" className="modal-form">
          <Form.Item
            name="warehouseId"
            label={t('stocktake.warehouse')}
            rules={[{ required: true, message: t('stocktake.warehouseRequired') }]}
          >
            <Select
              placeholder={t('stocktake.warehouseRequired')}
              options={warehouses.map((w) => ({ value: w.id, label: w.name }))}
            />
          </Form.Item>
          <Form.Item name="scope" label={t('stocktake.scope')}>
            <Radio.Group>
              <Radio value="all">{t('stocktake.scopeAll')}</Radio>
              <Radio value="partial">{t('stocktake.scopePartial')}</Radio>
            </Radio.Group>
          </Form.Item>
          {scope === 'partial' ? (
            <Form.Item
              name="productIds"
              label={t('stocktake.products')}
              rules={[{ required: true, message: t('stocktake.productsRequired') }]}
            >
              <Select
                mode="multiple"
                showSearch
                optionFilterProp="label"
                placeholder={t('stocktake.selectProducts')}
                options={products.map((p) => ({ value: p.id, label: `${p.sku || ''} ${p.name}`.trim() }))}
              />
            </Form.Item>
          ) : (
            <div className="scope-hint">{t('stocktake.scopeAllHint')}</div>
          )}
          <Form.Item name="remark" label={t('stocktake.remark')}>
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>

      {/* 盘点详情 / 录入实盘数 */}
      <Modal
        title={t('stocktake.detail')}
        open={detailOpen}
        onCancel={() => setDetailOpen(false)}
        width={1000}
        footer={null}
      >
        {detail && (
          <div className="stocktake-detail">
            <Descriptions size="small" column={3} bordered className="detail-desc">
              <Descriptions.Item label={t('stocktake.code')}>{detail.code}</Descriptions.Item>
              <Descriptions.Item label={t('stocktake.warehouse')}>{detail.warehouseName}</Descriptions.Item>
              <Descriptions.Item label={t('stocktake.status')}>
                <Tag color={STOCKTAKE_STATUS[detail.status]?.color}>
                  {t(STOCKTAKE_STATUS[detail.status]?.text || detail.status)}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label={t('stocktake.totalItems')}>{detail.totalItems}</Descriptions.Item>
              <Descriptions.Item label={t('stocktake.countedItems')}>{detail.countedItems}</Descriptions.Item>
              <Descriptions.Item label={t('stocktake.operator')}>{detail.operatorName || '-'}</Descriptions.Item>
              <Descriptions.Item label={t('stocktake.profitQty')}>
                <span className="qty-profit">{detail.profitQty}</span>
              </Descriptions.Item>
              <Descriptions.Item label={t('stocktake.lossQty')}>
                <span className="qty-loss">{detail.lossQty}</span>
              </Descriptions.Item>
              <Descriptions.Item label={t('stocktake.completedAt')}>{detail.completedAt || '-'}</Descriptions.Item>
            </Descriptions>

            <div className="detail-hint">{t('stocktake.bookHint')}</div>

            <div className="page-header">
              <Space>
                <Switch size="small" checked={onlyDiff} onChange={setOnlyDiff} />
                <span>{t('stocktake.onlyDiff')}</span>
              </Space>
              <Space wrap>
                <Button
                  icon={<DownloadOutlined />}
                  onClick={() => exportStocktake(detail.id, detail.code)}
                >
                  {t('stocktake.export')}
                </Button>
                {editable && (
                  <>
                    <Button
                      icon={<PlusOutlined />}
                      onClick={() => {
                        addForm.resetFields()
                        setAddOpen(true)
                      }}
                    >
                      {t('stocktake.addItem')}
                    </Button>
                    <Button icon={<SaveOutlined />} onClick={saveCounts}>
                      {t('stocktake.saveCounts')}
                    </Button>
                    <Popconfirm title={t('stocktake.confirmComplete')} onConfirm={doComplete}>
                      <Button type="primary" icon={<CheckOutlined />}>
                        {t('stocktake.complete')}
                      </Button>
                    </Popconfirm>
                  </>
                )}
              </Space>
            </div>

            <Table
              rowKey="id"
              size="small"
              loading={detailLoading}
              columns={itemColumns}
              dataSource={visibleItems}
              pagination={false}
              scroll={{ y: 360 }}
            />
          </div>
        )}
      </Modal>

      {/* 补录商品 */}
      <Modal
        title={t('stocktake.addItemTitle')}
        open={addOpen}
        onCancel={() => setAddOpen(false)}
        onOk={submitAddItem}
        destroyOnClose
      >
        <Form form={addForm} layout="vertical" className="modal-form">
          <Form.Item
            name="productId"
            label={t('stocktake.product')}
            rules={[{ required: true, message: t('stocktake.selectProduct') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('stocktake.selectProduct')}
              options={products.map((p) => ({ value: p.id, label: `${p.sku || ''} ${p.name}`.trim() }))}
            />
          </Form.Item>
          <Form.Item name="remark" label={t('stocktake.remark')}>
            <Input />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
