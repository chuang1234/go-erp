import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Card, Tabs, Form, Input, Button, message, Typography } from 'antd'
import { useAuth } from '@/store/AuthContext'

const { Title, Text } = Typography

export default function Login() {
  const { login, register } = useAuth()
  const navigate = useNavigate()
  const [loginForm] = Form.useForm()
  const [regForm] = Form.useForm()
  const [loginLoading, setLoginLoading] = useState(false)
  const [regLoading, setRegLoading] = useState(false)

  const onLogin = async (values: { username: string; password: string }) => {
    setLoginLoading(true)
    try {
      await login(values.username, values.password)
      message.success('登录成功')
      navigate('/dashboard')
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setLoginLoading(false)
    }
  }

  const onRegister = async (values: {
    companyName: string
    companyCode: string
    adminUsername: string
    adminPassword: string
    adminName: string
    adminEmail: string
    adminPhone?: string
  }) => {
    setRegLoading(true)
    try {
      await register(values)
      message.success('注册成功')
      navigate('/dashboard')
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setRegLoading(false)
    }
  }

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: '#f0f2f5',
      }}
    >
      <Card style={{ width: 420, boxShadow: '0 2px 12px rgba(0,0,0,0.1)' }}>
        <Title level={3} style={{ textAlign: 'center', marginBottom: 4 }}>
          企业 ERP 系统
        </Title>
        <Text type="secondary" style={{ display: 'block', textAlign: 'center', marginBottom: 24 }}>
          多租户企业管理平台
        </Text>
        <Tabs
          centered
          items={[
            {
              key: 'login',
              label: '登录',
              children: (
                <Form form={loginForm} layout="vertical" onFinish={onLogin}>
                  <Form.Item
                    name="username"
                    label="用户名"
                    rules={[{ required: true, message: '请输入用户名' }]}
                  >
                    <Input placeholder="登录用户名" autoComplete="username" />
                  </Form.Item>
                  <Form.Item
                    name="password"
                    label="密码"
                    rules={[{ required: true, message: '请输入密码' }]}
                  >
                    <Input.Password placeholder="密码" autoComplete="current-password" />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" block loading={loginLoading}>
                    登录
                  </Button>
                </Form>
              ),
            },
            {
              key: 'register',
              label: '注册租户',
              children: (
                <Form form={regForm} layout="vertical" onFinish={onRegister}>
                  <Form.Item
                    name="companyName"
                    label="公司名称"
                    rules={[{ required: true, message: '请输入公司名称' }]}
                  >
                    <Input placeholder="如：杭州鲸云科技" />
                  </Form.Item>
                  <Form.Item
                    name="companyCode"
                    label="租户编码"
                    rules={[{ required: true, message: '请输入租户编码（全局唯一）' }]}
                  >
                    <Input placeholder="如：JYTECH" />
                  </Form.Item>
                  <Form.Item
                    name="adminUsername"
                    label="管理员用户名"
                    rules={[{ required: true, message: '请输入管理员用户名' }]}
                  >
                    <Input placeholder="登录用户名" />
                  </Form.Item>
                  <Form.Item
                    name="adminPassword"
                    label="管理员密码"
                    rules={[{ required: true, min: 6, message: '密码至少 6 位' }]}
                  >
                    <Input.Password placeholder="至少 6 位" />
                  </Form.Item>
                  <Form.Item
                    name="adminName"
                    label="管理员姓名"
                    rules={[{ required: true, message: '请输入姓名' }]}
                  >
                    <Input placeholder="如：张三" />
                  </Form.Item>
                  <Form.Item
                    name="adminEmail"
                    label="邮箱"
                    rules={[{ required: true, type: 'email', message: '请输入有效邮箱' }]}
                  >
                    <Input placeholder="admin@example.com" />
                  </Form.Item>
                  <Form.Item name="adminPhone" label="手机号">
                    <Input placeholder="选填" />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" block loading={regLoading}>
                    注册并进入
                  </Button>
                </Form>
              ),
            },
          ]}
        />
      </Card>
    </div>
  )
}
