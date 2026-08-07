import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Card, Col, Row, Statistic, Typography, Table, Tag, Spin, Progress, Empty } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import type { EChartsOption } from 'echarts'
import {
  AppstoreOutlined,
  TeamOutlined,
  SolutionOutlined,
  ShopOutlined,
  ProfileOutlined,
  DollarOutlined,
  ShoppingOutlined,
  WarningOutlined,
} from '@ant-design/icons'
import { useAuth } from '@/store/AuthContext'
import { useTranslation } from '@/i18n'
import { getDashboard } from '@/api'
import EChart from '@/components/EChart'
import type { DashboardStats, LowStockItem } from '@/types'
import './Dashboard.less'

const { Title, Text } = Typography

const ROLE_LABEL: Record<string, string> = { admin: 'role.admin', manager: 'role.manager', staff: 'role.staff' }

const money = (v: number) => '¥' + v.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })

export default function Dashboard() {
  const { user } = useAuth()
  const { t, i18n } = useTranslation()
  const navigate = useNavigate()
  const [stats, setStats] = useState<DashboardStats | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let alive = true
    getDashboard()
      .then((res) => {
        if (alive) setStats(res.data)
      })
      .catch(() => {
        // 拦截器已处理
      })
      .finally(() => {
        if (alive) setLoading(false)
      })
    return () => {
      alive = false
    }
  }, [])

  // 订单状态 -> 中文标签（复用 order 节点的 status 文案）
  const statusLabel = (s: string) => t('order.status' + s.charAt(0).toUpperCase() + s.slice(1))

  // 订单状态分布（饼图）
  const orderStatusOption = useMemo<EChartsOption>(() => {
    const data = (stats?.orderStatusStats || []).map((s) => ({ name: statusLabel(s.status), value: s.count }))
    return {
      tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
      legend: { bottom: 0, type: 'scroll' },
      series: [
        {
          name: t('dashboard.chartOrderStatus'),
          type: 'pie',
          radius: ['42%', '70%'],
          center: ['50%', '44%'],
          avoidLabelOverlap: true,
          itemStyle: { borderRadius: 6, borderColor: '#fff', borderWidth: 2 },
          label: { show: true, formatter: '{b}\n{c}' },
          data,
        },
      ],
    }
  }, [stats, i18n.language])

  // 商品分类分布（横向柱状图）
  const categoryOption = useMemo<EChartsOption>(() => {
    const data = (stats?.categoryStats || [])
      .map((c) => ({ name: c.name === 'uncategorized' ? t('common.uncategorized') : c.name, value: c.count }))
      .sort((a, b) => b.value - a.value)
    return {
      tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
      grid: { left: 8, right: 16, bottom: 8, top: 16, containLabel: true },
      xAxis: { type: 'value', minInterval: 1 },
      yAxis: { type: 'category', data: data.map((d) => d.name), inverse: true },
      series: [
        {
          type: 'bar',
          data: data.map((d) => d.value),
          itemStyle: { color: '#1677ff', borderRadius: [0, 4, 4, 0] },
          barWidth: '55%',
        },
      ],
    }
  }, [stats, i18n.language])

  // 近 6 个月新增客户（面积折线图）
  const customerTrendOption = useMemo<EChartsOption>(() => {
    const trend = stats?.customerTrend || []
    return {
      tooltip: { trigger: 'axis' },
      grid: { left: 8, right: 16, bottom: 8, top: 16, containLabel: true },
      xAxis: { type: 'category', boundaryGap: false, data: trend.map((m) => m.month) },
      yAxis: { type: 'value', minInterval: 1 },
      series: [
        {
          type: 'line',
          smooth: true,
          showSymbol: true,
          areaStyle: { opacity: 0.15 },
          itemStyle: { color: '#52c41a' },
          data: trend.map((m) => m.count),
        },
      ],
    }
  }, [stats, i18n.language])

  const hasOrderStatus = (stats?.orderStatusStats?.length ?? 0) > 0
  const hasCategory = (stats?.categoryStats?.length ?? 0) > 0
  const hasCustomer = (stats?.customerTrend ?? []).some((m) => m.count > 0)

  const quickActions = [
    { key: 'products', title: t('menu.products'), icon: <AppstoreOutlined />, color: '#52c41a', desc: t('dashboard.descProducts') },
    { key: 'orders', title: t('menu.orders'), icon: <ProfileOutlined />, color: '#fa8c16', desc: t('dashboard.descOrders') },
    { key: 'purchases', title: t('menu.purchases'), icon: <ShoppingOutlined />, color: '#1677ff', desc: t('dashboard.descPurchases') },
    { key: 'inventories', title: t('menu.inventories'), icon: <ShopOutlined />, color: '#13c2c2', desc: t('dashboard.descInventories') },
  ]

  const warningColumns: ColumnsType<LowStockItem> = [
    {
      title: t('common.product'),
      key: 'name',
      render: (_: unknown, r: LowStockItem) => (
        <div>
          <div style={{ fontWeight: 600 }}>{r.name}</div>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {r.skuCode || '-'}
          </Text>
        </div>
      ),
    },
    {
      title: t('inventory.availableStock'),
      dataIndex: 'availableStock',
      width: 110,
      render: (v: number) => <span style={{ color: v === 0 ? '#cf1322' : '#fa8c16', fontWeight: 600 }}>{v}</span>,
    },
    {
      title: t('product.safetyStock'),
      dataIndex: 'warningThreshold',
      width: 100,
      render: (v: number) => (v > 0 ? v : <Text type="secondary">{t('common.notSet')}</Text>),
    },
    {
      title: t('dashboard.alertLevel'),
      dataIndex: 'level',
      width: 130,
      render: (lv: string) =>
        lv === 'out' ? <Tag color="red">{t('dashboard.outOfStock')}</Tag> : <Tag color="orange">{t('dashboard.belowSafety')}</Tag>,
    },
    {
      title: t('common.actions'),
      key: 'action',
      width: 100,
      render: () => <a onClick={() => navigate('/products')}>{t('dashboard.restock')}</a>,
    },
  ]

  return (
    <div className="dashboard-page">
      <Title level={3} className="page-title">
        {t('dashboard.overview')}
      </Title>
      <Text type="secondary">
        {t('dashboard.welcome', { name: user?.name || user?.username })} ｜{' '}
        {t('dashboard.currentRole', { role: user ? t(ROLE_LABEL[user.role] || user.role) : '-' })} ｜{' '}
        {stats?.monthLabel || ''}
      </Text>

      {loading ? (
        <div className="dashboard-loading">
          <Spin size="large" />
        </div>
      ) : (
        stats && (
          <>
            {/* 基础档案 + 订单 */}
            <Row gutter={16} className="dashboard-row">
              <Col span={4}>
                <Card>
                  <Statistic
                    title={t('dashboard.productTotal')}
                    value={stats.productTotal}
                    prefix={<AppstoreOutlined />}
                    suffix={<Text type="secondary" style={{ fontSize: 12 }}>{t('dashboard.onSaleCount', { count: stats.productOnSale })}</Text>}
                  />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title={t('dashboard.customerCount')} value={stats.customerTotal} prefix={<TeamOutlined />} />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title={t('dashboard.supplierCount')} value={stats.supplierTotal} prefix={<SolutionOutlined />} />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title={t('dashboard.warehouseCount')} value={stats.warehouseTotal} prefix={<ShopOutlined />} />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic
                    title={t('dashboard.processingOrders')}
                    value={stats.orderProcessing}
                    prefix={<ProfileOutlined />}
                    valueStyle={{ color: '#fa8c16' }}
                    suffix={<Text type="secondary" style={{ fontSize: 12 }}>{t('dashboard.totalCount', { count: stats.orderTotal })}</Text>}
                  />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title={t('dashboard.ordersThisMonth')} value={stats.orderThisMonth} prefix={<ProfileOutlined />} />
                </Card>
              </Col>
            </Row>

            {/* 资金 */}
            <Row gutter={16} className="dashboard-row">
              <Col span={6}>
                <Card>
                  <Statistic
                    title={`${stats.monthLabel}${t('dashboard.sales')}`}
                    value={money(stats.salesThisMonth)}
                    prefix={<DollarOutlined />}
                    valueStyle={{ color: '#cf1322' }}
                  />
                </Card>
              </Col>
              <Col span={6}>
                <Card>
                  <Statistic
                    title={`${stats.monthLabel}${t('dashboard.purchaseMonth')}`}
                    value={money(stats.purchaseThisMonth)}
                    prefix={<ShoppingOutlined />}
                    valueStyle={{ color: '#1677ff' }}
                  />
                </Card>
              </Col>
              <Col span={6}>
                <Card>
                  <Statistic title={t('dashboard.purchaseTotal')} value={money(stats.purchaseTotal)} prefix={<ShoppingOutlined />} />
                </Card>
              </Col>
              <Col span={6}>
                <Card>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <Statistic
                      title={t('dashboard.stockAlerts')}
                      value={stats.lowStockCount}
                      prefix={<WarningOutlined />}
                      valueStyle={{ color: stats.lowStockCount > 0 ? '#cf1322' : '#52c41a' }}
                    />
                    {stats.lowStockCount > 0 && (
                      <Progress
                        type="circle"
                        percent={Math.min(100, Math.round((stats.lowStockCount / Math.max(stats.productOnSale, 1)) * 100))}
                        size={48}
                        status="exception"
                      />
                    )}
                  </div>
                </Card>
              </Col>
            </Row>

            {/* 图表：订单/商品/客户统计 */}
            <Row gutter={16} className="dashboard-row">
              <Col span={8}>
                <Card title={t('dashboard.chartOrderStatus')} className="dashboard-card">
                  {hasOrderStatus ? (
                    <EChart option={orderStatusOption} height={300} />
                  ) : (
                    <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('dashboard.noChartData')} />
                  )}
                </Card>
              </Col>
              <Col span={8}>
                <Card title={t('dashboard.chartCategory')} className="dashboard-card">
                  {hasCategory ? (
                    <EChart option={categoryOption} height={300} />
                  ) : (
                    <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('dashboard.noChartData')} />
                  )}
                </Card>
              </Col>
              <Col span={8}>
                <Card title={t('dashboard.chartCustomerTrend')} className="dashboard-card">
                  {hasCustomer ? (
                    <EChart option={customerTrendOption} height={300} />
                  ) : (
                    <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('dashboard.noChartData')} />
                  )}
                </Card>
              </Col>
            </Row>

            {/* 库存预警明细 */}
            <Card
              title={
                <span>
                  <WarningOutlined style={{ color: stats.lowStockCount > 0 ? '#cf1322' : '#52c41a', marginRight: 8 }} />
                  {t('dashboard.stockAlertsTitle')}
                </span>
              }
              className="dashboard-card"
              extra={<a onClick={() => navigate('/products')}>{t('dashboard.goToProducts')}</a>}
            >
              {stats.lowStockItems.length === 0 ? (
                <Empty description={t('dashboard.noAlerts')} />
              ) : (
                <Table
                  rowKey="productId"
                  size="middle"
                  columns={warningColumns}
                  dataSource={stats.lowStockItems}
                  pagination={false}
                />
              )}
            </Card>
          </>
        )
      )}

      {/* 快捷入口 */}
      <Title level={4} className="dashboard-quick-title">
        {t('dashboard.quickActions')}
      </Title>
      <Row gutter={16}>
        {quickActions.map((a) => (
          <Col span={6} key={a.key}>
            <Card hoverable onClick={() => navigate(`/${a.key}`)} className="dashboard-quick-card">
              <div style={{ fontSize: 32, color: a.color }}>{a.icon}</div>
              <div style={{ marginTop: 8, fontWeight: 600 }}>{a.title}</div>
              <Text type="secondary" style={{ fontSize: 12 }}>
                {a.desc}
              </Text>
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  )
}
