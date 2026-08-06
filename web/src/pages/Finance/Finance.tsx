import { useEffect, useState, useCallback, useMemo } from 'react'
import {
  Tabs,
  Table,
  Button,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  DatePicker,
  Tag,
  message,
  Popconfirm,
  Card,
  Row,
  Col,
  Statistic,
  Space,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  PlusOutlined,
  ReloadOutlined,
  EditOutlined,
  DeleteOutlined,
  DownloadOutlined,
  CheckOutlined,
  SyncOutlined,
} from '@ant-design/icons'
import dayjs from 'dayjs'
import {
  getFinanceSummary,
  getReceivableList,
  createReceivable,
  updateReceivable,
  deleteReceivable,
  recordReceipt,
  markReceivablePaid,
  getPayableList,
  createPayable,
  updatePayable,
  deletePayable,
  recordPayment,
  markPayablePaid,
  getReceiptList,
  getPaymentList,
  syncReceivables,
  syncPayables,
  exportReceivables,
  exportPayables,
} from '@/api'
import {
  getCustomerList,
  getSupplierList,
} from '@/api'
import type {
  Receivable,
  Payable,
  Receipt,
  Payment,
  FinanceSummary,
  Customer,
  Supplier,
} from '@/types'
import { FINANCE_STATUS, PAY_METHOD } from '@/types'
import { useTranslation } from '@/i18n'
import './Finance.less'

const money = (n: number) => `¥${Number(n || 0).toFixed(2)}`

const SOURCE_KEY: Record<string, string> = {
  order: 'finance.sourceOrder',
  purchase: 'finance.sourcePurchase',
  manual: 'finance.sourceManual',
}

const methodOptions = (t: (k: string) => string) =>
  Object.entries(PAY_METHOD).map(([value, v]) => ({ value, label: t(v.text) }))

const statusTag = (t: (k: string) => string, status: string) => {
  const s = FINANCE_STATUS[status]
  return <Tag color={s?.color}>{t(s?.text || status)}</Tag>
}

const methodTag = (t: (k: string) => string, m: string) => {
  const s = PAY_METHOD[m]
  return <Tag color={s?.color}>{t(s?.text || m)}</Tag>
}

export default function Finance() {
  const { t } = useTranslation()
  const [active, setActive] = useState('receivable')

  // 客户 / 供应商下拉
  const [customers, setCustomers] = useState<Customer[]>([])
  const [suppliers, setSuppliers] = useState<Supplier[]>([])
  useEffect(() => {
    getCustomerList({ page: 1, size: 1000 }).then((r) => setCustomers(r.data.list || [])).catch(() => {})
    getSupplierList({ page: 1, size: 1000 }).then((r) => setSuppliers(r.data.list || [])).catch(() => {})
  }, [])

  // ---------- 应收账款 ----------
  const [recv, setRecv] = useState<Receivable[]>([])
  const [recvTotal, setRecvTotal] = useState(0)
  const [recvPage, setRecvPage] = useState(1)
  const [recvLoading, setRecvLoading] = useState(false)
  const [recvSearch, setRecvSearch] = useState('')
  const [recvStatus, setRecvStatus] = useState('')
  const [recvModal, setRecvModal] = useState<{ open: boolean; editing?: Receivable }>({ open: false })
  const [receiptModal, setReceiptModal] = useState<{ open: boolean; rec?: Receivable }>({ open: false })
  const [recvForm] = Form.useForm()
  const [receiptForm] = Form.useForm()

  const loadRecv = useCallback(async () => {
    setRecvLoading(true)
    try {
      const res = await getReceivableList({
        page: recvPage,
        size: 10,
        customerName: recvSearch || undefined,
        status: recvStatus || undefined,
      })
      setRecv(res.data.list || [])
      setRecvTotal(res.data.total)
    } catch {
      /* 拦截器已处理 */
    } finally {
      setRecvLoading(false)
    }
  }, [recvPage, recvSearch, recvStatus])

  useEffect(() => {
    if (active === 'receivable') loadRecv()
  }, [active, loadRecv])

  const openRecvAdd = () => {
    setRecvModal({ open: true })
    recvForm.resetFields()
    recvForm.setFieldsValue({ amount: 0 })
  }
  const openRecvEdit = (r: Receivable) => {
    setRecvModal({ open: true, editing: r })
    recvForm.setFieldsValue({
      customerId: r.customerId,
      invoiceNo: r.invoiceNo,
      amount: r.amount,
      dueDate: r.dueDate ? dayjs(r.dueDate) : undefined,
      remark: r.remark,
    })
  }
  const submitRecv = async () => {
    const v = await recvForm.validateFields()
    const payload = {
      customerId: v.customerId,
      invoiceNo: v.invoiceNo || '',
      amount: v.amount,
      dueDate: v.dueDate ? v.dueDate.format('YYYY-MM-DD') : '',
      remark: v.remark || '',
    }
    try {
      if (recvModal.editing) await updateReceivable(recvModal.editing.id, payload)
      else await createReceivable(payload)
      message.success(t('common.' + (recvModal.editing ? 'updated' : 'created')))
      setRecvModal({ open: false })
      loadRecv()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    }
  }
  const submitReceipt = async () => {
    const v = await receiptForm.validateFields()
    try {
      await recordReceipt(receiptModal.rec!.id, {
        amount: v.amount,
        method: v.method || 'other',
        receivedAt: v.receivedAt ? v.receivedAt.format('YYYY-MM-DD') : '',
        remark: v.remark || '',
      })
      message.success(t('finance.recordReceipt') + ' - ' + t('common.success'))
      setReceiptModal({ open: false })
      loadRecv()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    }
  }

  const recvColumns: ColumnsType<Receivable> = [
    { title: t('finance.customer'), dataIndex: 'customerName', width: 140 },
    { title: t('finance.invoiceNo'), dataIndex: 'invoiceNo', width: 130 },
    { title: t('finance.amount'), dataIndex: 'amount', width: 110, render: (v: number) => money(v) },
    { title: t('finance.paidAmount'), dataIndex: 'paidAmount', width: 110, render: (v: number) => money(v) },
    {
      title: t('finance.outstanding'),
      dataIndex: 'outstanding',
      width: 110,
      render: (v: number) => <span style={{ color: v > 0 ? '#cf1322' : '#389e0d', fontWeight: 600 }}>{money(v)}</span>,
    },
    { title: t('finance.dueDate'), dataIndex: 'dueDate', width: 120 },
    { title: t('finance.source'), dataIndex: 'sourceType', width: 100, render: (s: string) => t(SOURCE_KEY[s] || s) },
    { title: t('common.status'), dataIndex: 'status', width: 100, render: (s: string) => statusTag(t, s) },
    {
      title: t('common.actions'),
      key: 'action',
      width: 220,
      render: (_, r) => (
        <Space size="small">
          <Button type="link" size="small" icon={<CheckOutlined />} disabled={r.outstanding <= 0 || r.status === 'paid'} onClick={() => setReceiptModal({ open: true, rec: r })}>
            {t('finance.recordReceipt')}
          </Button>
          <Popconfirm title={t('finance.confirmMarkPaid')} onConfirm={async () => {
            try {
              await markReceivablePaid(r.id)
              message.success(t('finance.markPaid') + ' - ' + t('common.success'))
              loadRecv()
            } catch (e: unknown) {
              if (e instanceof Error) message.error(e.message)
            }
          }}>
            <Button type="link" size="small" disabled={r.outstanding <= 0 || r.status === 'paid'}>{t('finance.markPaid')}</Button>
          </Popconfirm>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openRecvEdit(r)}>{t('common.edit')}</Button>
          <Popconfirm title={t('common.confirmDelete')} onConfirm={async () => { await deleteReceivable(r.id); loadRecv() }}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  // ---------- 应付账款 ----------
  const [pay, setPay] = useState<Payable[]>([])
  const [payTotal, setPayTotal] = useState(0)
  const [payPage, setPayPage] = useState(1)
  const [payLoading, setPayLoading] = useState(false)
  const [paySearch, setPaySearch] = useState('')
  const [payStatus, setPayStatus] = useState('')
  const [payModal, setPayModal] = useState<{ open: boolean; editing?: Payable }>({ open: false })
  const [paymentModal, setPaymentModal] = useState<{ open: boolean; p?: Payable }>({ open: false })
  const [payForm] = Form.useForm()
  const [paymentForm] = Form.useForm()

  const loadPay = useCallback(async () => {
    setPayLoading(true)
    try {
      const res = await getPayableList({
        page: payPage,
        size: 10,
        supplierName: paySearch || undefined,
        status: payStatus || undefined,
      })
      setPay(res.data.list || [])
      setPayTotal(res.data.total)
    } catch {
      /* 拦截器已处理 */
    } finally {
      setPayLoading(false)
    }
  }, [payPage, paySearch, payStatus])

  useEffect(() => {
    if (active === 'payable') loadPay()
  }, [active, loadPay])

  const openPayAdd = () => {
    setPayModal({ open: true })
    payForm.resetFields()
    payForm.setFieldsValue({ amount: 0 })
  }
  const openPayEdit = (p: Payable) => {
    setPayModal({ open: true, editing: p })
    payForm.setFieldsValue({
      supplierId: p.supplierId,
      invoiceNo: p.invoiceNo,
      amount: p.amount,
      dueDate: p.dueDate ? dayjs(p.dueDate) : undefined,
      remark: p.remark,
    })
  }
  const submitPay = async () => {
    const v = await payForm.validateFields()
    const payload = {
      supplierId: v.supplierId,
      invoiceNo: v.invoiceNo || '',
      amount: v.amount,
      dueDate: v.dueDate ? v.dueDate.format('YYYY-MM-DD') : '',
      remark: v.remark || '',
    }
    try {
      if (payModal.editing) await updatePayable(payModal.editing.id, payload)
      else await createPayable(payload)
      message.success(t('common.' + (payModal.editing ? 'updated' : 'created')))
      setPayModal({ open: false })
      loadPay()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    }
  }
  const submitPayment = async () => {
    const v = await paymentForm.validateFields()
    try {
      await recordPayment(paymentModal.p!.id, {
        amount: v.amount,
        method: v.method || 'other',
        paidAt: v.paidAt ? v.paidAt.format('YYYY-MM-DD') : '',
        remark: v.remark || '',
      })
      message.success(t('finance.recordPayment'))
      setPaymentModal({ open: false })
      loadPay()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    }
  }

  const payColumns: ColumnsType<Payable> = [
    { title: t('finance.supplier'), dataIndex: 'supplierName', width: 140 },
    { title: t('finance.invoiceNo'), dataIndex: 'invoiceNo', width: 130 },
    { title: t('finance.amount'), dataIndex: 'amount', width: 110, render: (v: number) => money(v) },
    { title: t('finance.paidAmount'), dataIndex: 'paidAmount', width: 110, render: (v: number) => money(v) },
    {
      title: t('finance.outstanding'),
      dataIndex: 'outstanding',
      width: 110,
      render: (v: number) => <span style={{ color: v > 0 ? '#cf1322' : '#389e0d', fontWeight: 600 }}>{money(v)}</span>,
    },
    { title: t('finance.dueDate'), dataIndex: 'dueDate', width: 120 },
    { title: t('finance.source'), dataIndex: 'sourceType', width: 100, render: (s: string) => t(SOURCE_KEY[s] || s) },
    { title: t('common.status'), dataIndex: 'status', width: 100, render: (s: string) => statusTag(t, s) },
    {
      title: t('common.actions'),
      key: 'action',
      width: 220,
      render: (_, p) => (
        <Space size="small">
          <Button type="link" size="small" icon={<CheckOutlined />} disabled={p.outstanding <= 0 || p.status === 'paid'} onClick={() => setPaymentModal({ open: true, p })}>
            {t('finance.recordPayment')}
          </Button>
          <Popconfirm title={t('finance.confirmMarkPaid')} onConfirm={async () => {
            try {
              await markPayablePaid(p.id)
              message.success(t('finance.markPaid') + ' - ' + t('common.success'))
              loadPay()
            } catch (e: unknown) {
              if (e instanceof Error) message.error(e.message)
            }
          }}>
            <Button type="link" size="small" disabled={p.outstanding <= 0 || p.status === 'paid'}>{t('finance.markPaid')}</Button>
          </Popconfirm>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openPayEdit(p)}>{t('common.edit')}</Button>
          <Popconfirm title={t('common.confirmDelete')} onConfirm={async () => { await deletePayable(p.id); loadPay() }}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  // ---------- 收付款记录 ----------
  const [receipts, setReceipts] = useState<Receipt[]>([])
  const [receiptTotal, setReceiptTotal] = useState(0)
  const [payments, setPayments] = useState<Payment[]>([])
  const [paymentTotal, setPaymentTotal] = useState(0)
  const loadRecords = useCallback(async () => {
    try {
      const r = await getReceiptList({ page: 1, size: 100 })
      setReceipts(r.data.list || [])
      setReceiptTotal(r.data.total)
    } catch {
      /* ignore */
    }
    try {
      const p = await getPaymentList({ page: 1, size: 100 })
      setPayments(p.data.list || [])
      setPaymentTotal(p.data.total)
    } catch {
      /* ignore */
    }
  }, [])
  useEffect(() => {
    if (active === 'receipt' || active === 'payment') loadRecords()
  }, [active, loadRecords])

  const receiptColumns: ColumnsType<Receipt> = [
    { title: t('finance.customer'), dataIndex: 'customerName', width: 140 },
    { title: t('finance.amount'), dataIndex: 'amount', width: 120, render: (v: number) => money(v) },
    { title: t('finance.method'), dataIndex: 'method', width: 100, render: (m: string) => methodTag(t, m) },
    { title: t('finance.receivedAt'), dataIndex: 'receivedAt', width: 130 },
    { title: t('common.remark'), dataIndex: 'remark' },
  ]
  const paymentColumns: ColumnsType<Payment> = [
    { title: t('finance.supplier'), dataIndex: 'supplierName', width: 140 },
    { title: t('finance.amount'), dataIndex: 'amount', width: 120, render: (v: number) => money(v) },
    { title: t('finance.method'), dataIndex: 'method', width: 100, render: (m: string) => methodTag(t, m) },
    { title: t('finance.paidAt'), dataIndex: 'paidAt', width: 130 },
    { title: t('common.remark'), dataIndex: 'remark' },
  ]

  // ---------- 汇总 ----------
  const [summary, setSummary] = useState<FinanceSummary | null>(null)
  useEffect(() => {
    if (active === 'summary') {
      getFinanceSummary().then((r) => setSummary(r.data)).catch(() => {})
    }
  }, [active])

  const customerOptions = useMemo(() => customers.map((c) => ({ value: c.id, label: c.name })), [customers])
  const supplierOptions = useMemo(() => suppliers.map((s) => ({ value: s.id, label: s.name })), [suppliers])
  const statusFilterOptions = [
    { value: '', label: t('common.unlimited') },
    ...Object.entries(FINANCE_STATUS).map(([value, v]) => ({ value, label: t(v.text) })),
  ]

  const tabItems = [
    {
      key: 'receivable',
      label: t('finance.receivable'),
      children: (
        <div className="finance-tab">
          <div className="page-header">
            <Space>
              <Input.Search placeholder={t('finance.customer')} allowClear onSearch={setRecvSearch} onChange={(e) => !e.target.value && setRecvSearch('')} />
              <Select value={recvStatus} options={statusFilterOptions} style={{ width: 140 }} onChange={setRecvStatus} />
              <Button icon={<ReloadOutlined />} onClick={loadRecv}>{t('common.refresh')}</Button>
            </Space>
            <Space>
              <Button type="primary" icon={<PlusOutlined />} onClick={openRecvAdd}>{t('finance.addReceivable')}</Button>
              <Button icon={<SyncOutlined />} onClick={async () => { const r = await syncReceivables(); message.success(t('finance.syncSuccess', { n: r.data.created })) ; loadRecv() }}>{t('finance.syncFromOrders')}</Button>
              <Button icon={<DownloadOutlined />} onClick={() => exportReceivables({ customerName: recvSearch || undefined, status: recvStatus || undefined })}>{t('finance.export')}</Button>
            </Space>
          </div>
          <Table rowKey="id" loading={recvLoading} columns={recvColumns} dataSource={recv}
            pagination={{ total: recvTotal, current: recvPage, pageSize: 10, onChange: setRecvPage }} />
        </div>
      ),
    },
    {
      key: 'payable',
      label: t('finance.payable'),
      children: (
        <div className="finance-tab">
          <div className="page-header">
            <Space>
              <Input.Search placeholder={t('finance.supplier')} allowClear onSearch={setPaySearch} onChange={(e) => !e.target.value && setPaySearch('')} />
              <Select value={payStatus} options={statusFilterOptions} style={{ width: 140 }} onChange={setPayStatus} />
              <Button icon={<ReloadOutlined />} onClick={loadPay}>{t('common.refresh')}</Button>
            </Space>
            <Space>
              <Button type="primary" icon={<PlusOutlined />} onClick={openPayAdd}>{t('finance.addPayable')}</Button>
              <Button icon={<SyncOutlined />} onClick={async () => { const r = await syncPayables(); message.success(t('finance.syncSuccess', { n: r.data.created })); loadPay() }}>{t('finance.syncFromPurchases')}</Button>
              <Button icon={<DownloadOutlined />} onClick={() => exportPayables({ supplierName: paySearch || undefined, status: payStatus || undefined })}>{t('finance.export')}</Button>
            </Space>
          </div>
          <Table rowKey="id" loading={payLoading} columns={payColumns} dataSource={pay}
            pagination={{ total: payTotal, current: payPage, pageSize: 10, onChange: setPayPage }} />
        </div>
      ),
    },
    {
      key: 'receipt',
      label: t('finance.receipt'),
      children: (
        <Table rowKey="id" columns={receiptColumns} dataSource={receipts}
          pagination={{ total: receiptTotal, current: 1, pageSize: 100, showSizeChanger: false }} />
      ),
    },
    {
      key: 'payment',
      label: t('finance.payment'),
      children: (
        <Table rowKey="id" columns={paymentColumns} dataSource={payments}
          pagination={{ total: paymentTotal, current: 1, pageSize: 100, showSizeChanger: false }} />
      ),
    },
    {
      key: 'summary',
      label: t('finance.summary'),
      children: (
        <Row gutter={16} className="finance-summary">
          <Col span={8}><Card><Statistic title={t('finance.summaryReceivable')} value={money(summary?.totalReceivable || 0)} valueStyle={{ color: '#cf1322' }} /></Card></Col>
          <Col span={8}><Card><Statistic title={t('finance.summaryReceived')} value={money(summary?.totalReceived || 0)} valueStyle={{ color: '#389e0d' }} /></Card></Col>
          <Col span={8}><Card><Statistic title={t('finance.summaryOverdue')} value={money(summary?.overdueReceivable || 0)} valueStyle={{ color: '#cf1322' }} /></Card></Col>
          <Col span={8}><Card><Statistic title={t('finance.summaryPayable')} value={money(summary?.totalPayable || 0)} valueStyle={{ color: '#cf1322' }} /></Card></Col>
          <Col span={8}><Card><Statistic title={t('finance.summaryPaid')} value={money(summary?.totalPaid || 0)} valueStyle={{ color: '#389e0d' }} /></Card></Col>
        </Row>
      ),
    },
  ]

  return (
    <div className="finance-page">
      <div className="page-header">
        <h2 className="page-title">{t('finance.title')}</h2>
      </div>
      <Tabs activeKey={active} items={tabItems} onChange={setActive} />

      {/* 应收账款 新增/编辑 */}
      <Modal maskClosable={false} title={recvModal.editing ? t('common.edit') : t('finance.addReceivable')} open={recvModal.open}
        onOk={submitRecv} onCancel={() => setRecvModal({ open: false })} destroyOnClose>
        <Form form={recvForm} layout="vertical" className="modal-form">
          <Form.Item name="customerId" label={t('finance.customer')} rules={[{ required: true, message: t('common.pleaseSelect') }]}>
            <Select options={customerOptions} showSearch optionFilterProp="label" placeholder={t('finance.customer')} />
          </Form.Item>
          <Form.Item name="invoiceNo" label={t('finance.invoiceNo')}><Input /></Form.Item>
          <Form.Item name="amount" label={t('finance.amount')} rules={[{ required: true, message: t('common.pleaseEnterAmount') }]}>
            <InputNumber min={0} precision={2} className="full-width" />
          </Form.Item>
          <Form.Item name="dueDate" label={t('finance.dueDate')}><DatePicker className="full-width" /></Form.Item>
          <Form.Item name="remark" label={t('common.remark')}><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>

      {/* 收款 */}
      <Modal maskClosable={false} title={t('finance.recordReceipt')} open={receiptModal.open}
        onOk={submitReceipt} onCancel={() => setReceiptModal({ open: false })} destroyOnClose>
        <p style={{ color: '#888' }}>{receiptModal.rec ? `${t('finance.outstanding')}: ${money(receiptModal.rec.outstanding)}` : ''}</p>
        <Form form={receiptForm} layout="vertical" className="modal-form" initialValues={{ method: 'bank' }}>
          <Form.Item name="amount" label={t('finance.amount')} rules={[{ required: true, message: t('common.pleaseEnterAmount') }]}>
            <InputNumber min={0} precision={2} className="full-width" />
          </Form.Item>
          <Form.Item name="method" label={t('finance.method')}>
            <Select options={methodOptions(t)} />
          </Form.Item>
          <Form.Item name="receivedAt" label={t('finance.receivedAt')} initialValue={dayjs()}>
            <DatePicker className="full-width" />
          </Form.Item>
          <Form.Item name="remark" label={t('common.remark')}><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>

      {/* 应付账款 新增/编辑 */}
      <Modal maskClosable={false} title={payModal.editing ? t('common.edit') : t('finance.addPayable')} open={payModal.open}
        onOk={submitPay} onCancel={() => setPayModal({ open: false })} destroyOnClose>
        <Form form={payForm} layout="vertical" className="modal-form">
          <Form.Item name="supplierId" label={t('finance.supplier')} rules={[{ required: true, message: t('common.pleaseSelect') }]}>
            <Select options={supplierOptions} showSearch optionFilterProp="label" placeholder={t('finance.supplier')} />
          </Form.Item>
          <Form.Item name="invoiceNo" label={t('finance.invoiceNo')}><Input /></Form.Item>
          <Form.Item name="amount" label={t('finance.amount')} rules={[{ required: true, message: t('common.pleaseEnterAmount') }]}>
            <InputNumber min={0} precision={2} className="full-width" />
          </Form.Item>
          <Form.Item name="dueDate" label={t('finance.dueDate')}><DatePicker className="full-width" /></Form.Item>
          <Form.Item name="remark" label={t('common.remark')}><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>

      {/* 付款 */}
      <Modal maskClosable={false} title={t('finance.recordPayment')} open={paymentModal.open}
        onOk={submitPayment} onCancel={() => setPaymentModal({ open: false })} destroyOnClose>
        <p style={{ color: '#888' }}>{paymentModal.p ? `${t('finance.outstanding')}: ${money(paymentModal.p.outstanding)}` : ''}</p>
        <Form form={paymentForm} layout="vertical" className="modal-form" initialValues={{ method: 'bank' }}>
          <Form.Item name="amount" label={t('finance.amount')} rules={[{ required: true, message: t('common.pleaseEnterAmount') }]}>
            <InputNumber min={0} precision={2} className="full-width" />
          </Form.Item>
          <Form.Item name="method" label={t('finance.method')}>
            <Select options={methodOptions(t)} />
          </Form.Item>
          <Form.Item name="paidAt" label={t('finance.paidAt')} initialValue={dayjs()}>
            <DatePicker className="full-width" />
          </Form.Item>
          <Form.Item name="remark" label={t('common.remark')}><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
