import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Card,
  Col,
  Row,
  Statistic,
  Typography,
  Table,
  Tag,
  Spin,
  Progress,
  Empty,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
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
import { getDashboard } from '@/api'
import type { DashboardStats, LowStockItem } from '@/types'

const { Title, Text } = Typography

const ROLE_LABEL: Record<string, string> = {
  admin: '管理员',
  manager: '经理',
  staff: '员工',
}

const money = (v: number) => '¥' + v.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })

export default function Dashboard() {
  const { user } = useAuth()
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

  const quickActions = [
    { key: 'products', title: '商品管理', icon: <AppstoreOutlined />, color: '#52c41a', desc: '维护商品与安全库存' },
    { key: 'orders', title: '订单管理', icon: <ProfileOutlined />, color: '#fa8c16', desc: '创建与跟踪订单' },
    { key: 'purchases', title: '采购入库', icon: <ShoppingOutlined />, color: '#1677ff', desc: '补货采购' },
    { key: 'inventories', title: '库存管理', icon: <ShopOutlined />, color: '#13c2c2', desc: '查看库存流水' },
  ]

  const warningColumns: ColumnsType<LowStockItem> = [
    {
      title: '商品',
      key: 'name',
      render: (_: unknown, r: LowStockItem) => (
        <div>
          <div style={{ fontWeight: 600 }}>{r.name}</div>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {r.sku || '-'}
          </Text>
        </div>
      ),
    },
    {
      title: '可用库存',
      dataIndex: 'availableStock',
      width: 110,
      render: (v: number) => <span style={{ color: v === 0 ? '#cf1322' : '#fa8c16', fontWeight: 600 }}>{v}</span>,
    },
    {
      title: '安全库存',
      dataIndex: 'warningThreshold',
      width: 100,
      render: (v: number) => (v > 0 ? v : <Text type="secondary">未设置</Text>),
    },
    {
      title: '预警级别',
      dataIndex: 'level',
      width: 130,
      render: (lv: string) =>
        lv === 'out' ? <Tag color="red">缺货</Tag> : <Tag color="orange">低于安全库存</Tag>,
    },
    {
      title: '操作',
      key: 'action',
      width: 100,
      render: () => <a onClick={() => navigate('/products')}>去补货</a>,
    },
  ]

  return (
    <div>
      <Title level={3} style={{ marginBottom: 4 }}>
        经营概览
      </Title>
      <Text type="secondary">
        欢迎回来，{user?.name || user?.username} ｜ 当前角色：
        {user ? ROLE_LABEL[user.role] || user.role : '-'} ｜{' '}
        {stats?.monthLabel || ''}
      </Text>

      {loading ? (
        <div style={{ textAlign: 'center', padding: 80 }}>
          <Spin size="large" />
        </div>
      ) : (
        stats && (
          <>
            {/* 基础档案 + 订单 */}
            <Row gutter={16} style={{ marginTop: 20 }}>
              <Col span={4}>
                <Card>
                  <Statistic
                    title="商品总数"
                    value={stats.productTotal}
                    prefix={<AppstoreOutlined />}
                    suffix={<Text type="secondary" style={{ fontSize: 12 }}>在售 {stats.productOnSale}</Text>}
                  />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title="客户数" value={stats.customerTotal} prefix={<TeamOutlined />} />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title="供应商数" value={stats.supplierTotal} prefix={<SolutionOutlined />} />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title="仓库数" value={stats.warehouseTotal} prefix={<ShopOutlined />} />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic
                    title="进行中订单"
                    value={stats.orderProcessing}
                    prefix={<ProfileOutlined />}
                    valueStyle={{ color: '#fa8c16' }}
                    suffix={<Text type="secondary" style={{ fontSize: 12 }}>共 {stats.orderTotal}</Text>}
                  />
                </Card>
              </Col>
              <Col span={4}>
                <Card>
                  <Statistic title="本月订单" value={stats.orderThisMonth} prefix={<ProfileOutlined />} />
                </Card>
              </Col>
            </Row>

            {/* 资金 */}
            <Row gutter={16} style={{ marginTop: 16 }}>
              <Col span={6}>
                <Card>
                  <Statistic
                    title={`${stats.monthLabel}销售额`}
                    value={money(stats.salesThisMonth)}
                    prefix={<DollarOutlined />}
                    valueStyle={{ color: '#cf1322' }}
                  />
                </Card>
              </Col>
              <Col span={6}>
                <Card>
                  <Statistic
                    title={`${stats.monthLabel}采购额`}
                    value={money(stats.purchaseThisMonth)}
                    prefix={<ShoppingOutlined />}
                    valueStyle={{ color: '#1677ff' }}
                  />
                </Card>
              </Col>
              <Col span={6}>
                <Card>
                  <Statistic title="采购总额" value={money(stats.purchaseTotal)} prefix={<ShoppingOutlined />} />
                </Card>
              </Col>
              <Col span={6}>
                <Card>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <Statistic
                      title="库存预警"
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

            {/* 库存预警明细 */}
            <Card
              title={
                <span>
                  <WarningOutlined style={{ color: stats.lowStockCount > 0 ? '#cf1322' : '#52c41a', marginRight: 8 }} />
                  库存预警（仅统计在售商品）
                </span>
              }
              style={{ marginTop: 16 }}
              extra={<a onClick={() => navigate('/products')}>前往商品管理</a>}
            >
              {stats.lowStockItems.length === 0 ? (
                <Empty description="当前无库存预警，库存健康" />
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
      <Title level={4} style={{ marginTop: 32 }}>
        快捷入口
      </Title>
      <Row gutter={16}>
        {quickActions.map((a) => (
          <Col span={6} key={a.key}>
            <Card hoverable onClick={() => navigate(`/${a.key}`)} style={{ textAlign: 'center' }}>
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
