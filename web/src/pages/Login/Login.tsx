import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Card, Tabs, Form, Input, Button, message, Typography } from 'antd'
import { useAuth } from '@/store/AuthContext'
import { useTranslation } from '@/i18n'
import './Login.less'

const { Title, Text } = Typography

export default function Login() {
  const { login, register } = useAuth()
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [loginForm] = Form.useForm()
  const [regForm] = Form.useForm()
  const [loginLoading, setLoginLoading] = useState(false)
  const [regLoading, setRegLoading] = useState(false)

  const onLogin = async (values: { username: string; password: string }) => {
    setLoginLoading(true)
    try {
      await login(values.username, values.password)
      message.success(t('common.loginSuccess'))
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
      message.success(t('common.registerSuccess'))
      navigate('/dashboard')
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setRegLoading(false)
    }
  }

  return (
    <div className="login-page">
      <Card className="login-card">
        <Title level={3} className="login-title">
          {t('app.title')}
        </Title>
        <Text type="secondary" className="login-subtitle">
          {t('app.subtitle')}
        </Text>
        <Tabs
          centered
          items={[
            {
              key: 'login',
              label: t('login.signIn'),
              children: (
                <Form form={loginForm} layout="vertical" onFinish={onLogin}>
                  <Form.Item
                    name="username"
                    label={t('common.username')}
                    rules={[{ required: true, message: t('common.pleaseEnterUsername') }]}
                  >
                    <Input placeholder={t('login.usernamePlaceholder')} autoComplete="username" />
                  </Form.Item>
                  <Form.Item
                    name="password"
                    label={t('common.password')}
                    rules={[{ required: true, message: t('common.pleaseEnterPassword') }]}
                  >
                    <Input.Password placeholder={t('common.password')} autoComplete="current-password" />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" block loading={loginLoading}>
                    {t('login.signIn')}
                  </Button>
                </Form>
              ),
            },
            {
              key: 'register',
              label: t('login.register'),
              children: (
                <Form form={regForm} layout="vertical" onFinish={onRegister}>
                  <Form.Item
                    name="companyName"
                    label={t('login.companyName')}
                    rules={[{ required: true, message: t('login.companyNameRequired') }]}
                  >
                    <Input placeholder={t('login.companyNamePlaceholder')} />
                  </Form.Item>
                  <Form.Item
                    name="companyCode"
                    label={t('login.tenantCode')}
                    rules={[{ required: true, message: t('login.tenantCodeRequired') }]}
                  >
                    <Input placeholder={t('login.tenantCodePlaceholder')} />
                  </Form.Item>
                  <Form.Item
                    name="adminUsername"
                    label={t('login.adminUsername')}
                    rules={[{ required: true, message: t('login.adminUsernameRequired') }]}
                  >
                    <Input placeholder={t('login.usernamePlaceholder')} />
                  </Form.Item>
                  <Form.Item
                    name="adminPassword"
                    label={t('login.adminPassword')}
                    rules={[{ required: true, min: 6, message: t('common.passwordAtLeast6') }]}
                  >
                    <Input.Password placeholder={t('common.passwordMin6')} />
                  </Form.Item>
                  <Form.Item
                    name="adminName"
                    label={t('login.adminName')}
                    rules={[{ required: true, message: t('login.adminNameRequired') }]}
                  >
                    <Input placeholder={t('login.adminNamePlaceholder')} />
                  </Form.Item>
                  <Form.Item
                    name="adminEmail"
                    label={t('common.email')}
                    rules={[{ required: true, type: 'email', message: t('login.emailRequired') }]}
                  >
                    <Input placeholder="admin@example.com" />
                  </Form.Item>
                  <Form.Item name="adminPhone" label={t('common.phone')}>
                    <Input placeholder={t('common.optional')} />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" block loading={regLoading}>
                    {t('login.registerSubmit')}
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
