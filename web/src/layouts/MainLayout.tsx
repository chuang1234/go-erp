import { useState } from 'react'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { Layout, Menu, theme, Dropdown, Avatar, Tag } from 'antd'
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
} from '@ant-design/icons'
import { useAuth } from '@/store/AuthContext'

const { Header, Sider, Content } = Layout

const ROLE_LABEL: Record<string, string> = { admin: '管理员', manager: '经理', staff: '员工' }

export default function MainLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const navigate = useNavigate()
  const location = useLocation()
  const { user, logout } = useAuth()

  const selectedKey = '/' + location.pathname.split('/')[1]
  const isAdmin = user?.role === 'admin'

  const menuItems: MenuProps['items'] = [
    { key: '/dashboard', icon: <DashboardOutlined />, label: '仪表盘' },
    ...(isAdmin ? [{ key: '/users', icon: <UserOutlined />, label: '用户管理' }] : []),
    { key: '/warehouses', icon: <ShopOutlined />, label: '仓库管理' },
    { key: '/categories', icon: <TagsOutlined />, label: '商品目录' },
    { key: '/products', icon: <AppstoreOutlined />, label: '商品管理' },
    { key: '/inventories', icon: <DatabaseOutlined />, label: '库存管理' },
    { key: '/orders', icon: <ProfileOutlined />, label: '订单管理' },
    { key: '/customers', icon: <TeamOutlined />, label: '客户管理' },
    { key: '/suppliers', icon: <SolutionOutlined />, label: '供应商管理' },
    { key: '/purchases', icon: <InboxOutlined />, label: '采购入库' },
    { key: '/profile', icon: <SafetyOutlined />, label: '个人信息' },
  ]

  const userMenu: MenuProps['items'] = [
    { key: 'profile', icon: <SafetyOutlined />, label: '个人信息', onClick: () => navigate('/profile') },
    { key: 'logout', icon: <LogoutOutlined />, label: '退出登录', onClick: () => logout() },
  ]

  const {
    token: { colorBgContainer, borderRadiusLG },
  } = theme.useToken()

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider trigger={null} collapsible collapsed={collapsed}>
        <div
          style={{
            height: 48,
            margin: 12,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: '#fff',
            fontSize: collapsed ? 14 : 18,
            fontWeight: 600,
            whiteSpace: 'nowrap',
            overflow: 'hidden',
          }}
        >
          {collapsed ? 'ERP' : '企业 ERP'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[selectedKey]}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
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
          <Dropdown menu={{ items: userMenu }} placement="bottomRight">
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer' }}>
              <Avatar icon={<UserOutlined />} />
              <span>{user?.name || user?.username}</span>
              <Tag color={user?.role === 'admin' ? 'purple' : user?.role === 'manager' ? 'blue' : 'default'}>
                {user ? ROLE_LABEL[user.role] || user.role : ''}
              </Tag>
            </div>
          </Dropdown>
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
