import { useEffect, useState, useCallback } from 'react'
import { Card, Form, Select, InputNumber, Input, Button, message, Alert, Space } from 'antd'
import { SwapOutlined, ReloadOutlined } from '@ant-design/icons'
import { transferInventory, getWarehouseList, getProductList, getInventoryList } from '@/api'
import type { Warehouse, Product, TransferInventoryRequest } from '@/types'
import { useTranslation } from '@/i18n'
import { formatProductPrice } from '@/utils/productEnums'
import './InventoryTransfer.less'

export default function InventoryTransfer() {
  const { t } = useTranslation()
  const [form] = Form.useForm<TransferInventoryRequest>()
  const [warehouses, setWarehouses] = useState<Warehouse[]>([])
  const [products, setProducts] = useState<Product[]>([])
  const [submitting, setSubmitting] = useState(false)
  const [currentStock, setCurrentStock] = useState<number | null>(null)

  // 实时监听源仓库 / 商品，联动查询当前可用库存
  const fromWarehouseId = Form.useWatch('fromWarehouseId', form)
  const productId = Form.useWatch('productId', form)

  const loadOptions = useCallback(async () => {
    try {
      const [w, p] = await Promise.all([getWarehouseList({ page: 1, size: 200 }), getProductList({ page: 1, size: 200 })])
      setWarehouses(w.data.list || [])
      setProducts(p.data.list || [])
    } catch {
      // 拦截器已处理
    }
  }, [])

  useEffect(() => {
    loadOptions()
  }, [loadOptions])

  // 源仓库 + 商品确定时，查当前可用库存，辅助用户填写数量
  useEffect(() => {
    let cancelled = false
    if (!fromWarehouseId || !productId) {
      setCurrentStock(null)
      return
    }
    setCurrentStock(null)
    getInventoryList({ page: 1, size: 1, warehouseId: fromWarehouseId, productId })
      .then((res) => {
        if (cancelled) return
        setCurrentStock(res.data.list?.[0]?.quantity ?? 0)
      })
      .catch(() => {
        if (!cancelled) setCurrentStock(null)
      })
    return () => {
      cancelled = true
    }
  }, [fromWarehouseId, productId])

  const handleSubmit = async () => {
    let v: TransferInventoryRequest
    try {
      v = await form.validateFields()
    } catch {
      return
    }
    if (v.fromWarehouseId === v.toWarehouseId) {
      message.error(t('inventory.sameWarehouseError'))
      return
    }
    try {
      setSubmitting(true)
      await transferInventory({
        fromWarehouseId: v.fromWarehouseId,
        toWarehouseId: v.toWarehouseId,
        productId: v.productId,
        quantity: v.quantity,
        remark: v.remark,
      })
      message.success(t('inventory.transferred'))
      form.resetFields()
      setCurrentStock(null)
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleReset = () => {
    form.resetFields()
    setCurrentStock(null)
  }

  return (
    <div className="inventory-transfer-page">
      <div className="page-header">
        <div>
          <h2 className="page-title">{t('inventory.transferTitle')}</h2>
          <p className="page-subtitle">{t('inventory.transferSubtitle')}</p>
        </div>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={loadOptions}>
            {t('common.refresh')}
          </Button>
        </Space>
      </div>

      <Card className="transfer-card">
        <Form form={form} layout="vertical" className="transfer-form">
          <Form.Item
            name="fromWarehouseId"
            label={t('inventory.fromWarehouse')}
            rules={[{ required: true, message: t('inventory.fromWarehouseRequired') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('inventory.fromWarehouse')}
              options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || t('common.noRegion')}）` }))}
            />
          </Form.Item>

          <Form.Item
            name="toWarehouseId"
            label={t('inventory.toWarehouse')}
            rules={[{ required: true, message: t('inventory.toWarehouseRequired') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('inventory.toWarehouse')}
              options={warehouses.map((w) => ({ value: w.id, label: `${w.name}（${w.salesRegions || t('common.noRegion')}）` }))}
            />
          </Form.Item>

          <Form.Item
            name="productId"
            label={t('common.product')}
            rules={[{ required: true, message: t('inventory.productRequired') }]}
          >
            <Select
              showSearch
              optionFilterProp="label"
              placeholder={t('common.product')}
              options={products.map((p) => ({ value: p.id, label: `${p.name}（${formatProductPrice(p.price, p.currency)}）` }))}
            />
          </Form.Item>

          {currentStock !== null && (
            <Alert
              type="info"
              showIcon
              className="stock-hint"
              message={`${t('inventory.currentStock')}：${currentStock}`}
            />
          )}

          <Form.Item
            name="quantity"
            label={t('inventory.transferQuantity')}
            rules={[{ required: true, message: t('inventory.quantityRequired') }]}
          >
            <InputNumber min={1} precision={0} className="full-width" />
          </Form.Item>

          <Form.Item name="remark" label={t('common.remark')}>
            <Input placeholder={t('inventory.remarkPlaceholder')} />
          </Form.Item>

          <Space>
            <Button type="primary" icon={<SwapOutlined />} loading={submitting} onClick={handleSubmit}>
              {t('inventory.transferConfirm')}
            </Button>
            <Button onClick={handleReset}>{t('inventory.transferReset')}</Button>
          </Space>
        </Form>
      </Card>
    </div>
  )
}
