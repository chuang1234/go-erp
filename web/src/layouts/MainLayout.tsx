import { useState, useEffect } from 'react'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { Layout, Menu, theme, Dropdown, Avatar, Tag, Select } from 'antd'
import type { MenuProps } from 'antd'
import {
  DashboardOutlined,
  UserOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  ShopOutlined,
  AppstoreOutlined,
  ProfileOutlined,
  SafetyOutlined,
  LogoutOutlined,
  TagsOutlined,
  DatabaseOutlined,
  TeamOutlined,
  SolutionOutlined,
  InboxOutlined,
  RobotOutlined,
  HistoryOutlined,
  SwapOutlined,
  AccountBookOutlined,
  AuditOutlined,
} from '@ant-design/icons'
import { useAuth } from '@/store/AuthContext'
import { useTranslation } from '@/i18n'
import './MainLayout.less'

const { Header, Sider, Content } = Layout

const ROLE_LABEL: Record<string, string> = { admin: 'role.admin', manager: 'role.manager', staff: 'role.staff' }

export default function MainLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const navigate = useNavigate()
  const location = useLocation()
  const { user, logout } = useAuth()
  const { t, i18n } = useTranslation()

  const selectedKey = '/' + location.pathname.split('/')[1]
  const isAdmin = user?.role === 'admin'

  // 路由 -> 所属一级分组（用于自动展开当前分组）
  const PARENT_OF: Record<string, string> = {
    '/warehouses': 'sub-products',
    '/categories': 'sub-products',
    '/products': 'sub-products',
    '/inventories': 'sub-products',
    '/inventory-transfers': 'sub-products',
    '/stocktakes': 'sub-products',
    '/orders': 'sub-sales',
    '/order-history': 'sub-sales',
    '/customers': 'sub-sales',
    '/purchases': 'sub-purchase',
    '/suppliers': 'sub-purchase',
    '/finance': 'sub-finance',
    '/users': 'sub-system',
    '/profile': 'sub-system',
  }

  const [openKeys, setOpenKeys] = useState<string[]>(() => {
    const p = PARENT_OF[selectedKey]
    return p ? [p] : []
  })
  // 路由切换时自动展开当前所属分组
  useEffect(() => {
    const p = PARENT_OF[selectedKey]
    if (p) setOpenKeys([p])
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedKey])

  const menuItems: MenuProps['items'] = [
    { key: '/dashboard', icon: <DashboardOutlined />, label: t('menu.dashboard') },
    {
      key: 'sub-products',
      icon: <AppstoreOutlined />,
      label: t('menu.groupProducts'),
      children: [
        { key: '/warehouses', icon: <ShopOutlined />, label: t('menu.warehouses') },
        { key: '/categories', icon: <TagsOutlined />, label: t('menu.categories') },
        { key: '/products', icon: <AppstoreOutlined />, label: t('menu.products') },
        { key: '/inventories', icon: <DatabaseOutlined />, label: t('menu.inventories') },
        { key: '/inventory-transfers', icon: <SwapOutlined />, label: t('inventory.transferTitle') },
        { key: '/stocktakes', icon: <AuditOutlined />, label: t('menu.stocktake') },
      ],
    },
    {
      key: 'sub-sales',
      icon: <ProfileOutlined />,
      label: t('menu.groupSales'),
      children: [
        { key: '/orders', icon: <ProfileOutlined />, label: t('menu.orders') },
        { key: '/order-history', icon: <HistoryOutlined />, label: t('menu.orderHistory') },
        { key: '/customers', icon: <TeamOutlined />, label: t('menu.customers') },
      ],
    },
    {
      key: 'sub-purchase',
      icon: <InboxOutlined />,
      label: t('menu.groupPurchase'),
      children: [
        { key: '/purchases', icon: <InboxOutlined />, label: t('menu.purchases') },
        { key: '/suppliers', icon: <SolutionOutlined />, label: t('menu.suppliers') },
      ],
    },
    {
      key: 'sub-finance',
      icon: <AccountBookOutlined />,
      label: t('menu.groupFinance'),
      children: [
        { key: '/finance', icon: <AccountBookOutlined />, label: t('menu.finance') },
      ],
    },
    ...(isAdmin
      ? [
          {
            key: 'sub-system',
            icon: <SafetyOutlined />,
            label: t('menu.groupSystem'),
            children: [
              { key: '/users', icon: <UserOutlined />, label: t('menu.users') },
              { key: '/profile', icon: <SafetyOutlined />, label: t('menu.profile') },
            ],
          },
        ]
      : [{ key: '/profile', icon: <SafetyOutlined />, label: t('menu.profile') }]),
    { key: '/ai', icon: <RobotOutlined />, label: t('menu.ai') },
  ]

  const userMenu: MenuProps['items'] = [
    { key: 'profile', icon: <SafetyOutlined />, label: t('menu.profile'), onClick: () => navigate('/profile') },
    { key: 'logout', icon: <LogoutOutlined />, label: t('common.logout'), onClick: () => logout() },
  ]

  const {
    token: { colorBgContainer, borderRadiusLG },
  } = theme.useToken()

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider trigger={null} collapsible collapsed={collapsed} width={256}>
        <div className="layout-logo">
          {collapsed ? t('app.shortName') : t('app.name')}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          inlineCollapsed={collapsed}
          selectedKeys={[selectedKey]}
          {...(!collapsed
            ? { openKeys, onOpenChange: (keys) => setOpenKeys(keys as string[]) }
            : {})}
          items={menuItems}
          onClick={({ key }) => {
            if (!key.startsWith('sub-')) navigate(key)
          }}
        />
      </Sider>
      <Layout>
        <Header
          style={{
            padding: '0 16px',
            background: colorBgContainer,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
          }}
        >
          {collapsed ? (
            <MenuUnfoldOutlined style={{ fontSize: 18, cursor: 'pointer' }} onClick={() => setCollapsed(false)} />
          ) : (
            <MenuFoldOutlined style={{ fontSize: 18, cursor: 'pointer' }} onClick={() => setCollapsed(true)} />
          )}
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <Select
              className="lang-switch"
              value={i18n.language}
              onChange={(v) => i18n.changeLanguage(v)}
              options={[
                { value: 'zh-CN', label: '中文' },
                { value: 'en-US', label: 'English' },
              ]}
            />
            <Dropdown menu={{ items: userMenu }} placement="bottomRight">
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer' }}>
                <Avatar icon={<UserOutlined />} />
                <span>{user?.name || user?.username}</span>
                <Tag color={user?.role === 'admin' ? 'purple' : user?.role === 'manager' ? 'blue' : 'default'}>
                  {user ? t(ROLE_LABEL[user.role] || user.role) : ''}
                </Tag>
              </div>
            </Dropdown>
          </div>
        </Header>
        <Content
          style={{
            margin: 16,
            padding: 24,
            minHeight: 280,
            background: colorBgContainer,
            borderRadius: borderRadiusLG,
          }}
        >
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  )
}
