import { useEffect, useState } from 'react'
import { Card, Form, Input, Button, message, Descriptions, Spin } from 'antd'
import { useAuth } from '@/store/AuthContext'
import { updateProfile, changePassword } from '@/api'
import type { UpdateProfileRequest, ChangePasswordRequest } from '@/types'
import dayjs from 'dayjs'

const ROLE_LABEL: Record<string, string> = { admin: '管理员', manager: '经理', staff: '员工' }

export default function Profile() {
  const { user, refreshUser } = useAuth()
  const [profileForm] = Form.useForm()
  const [pwdForm] = Form.useForm()
  const [saving, setSaving] = useState(false)
  const [changing, setChanging] = useState(false)

  useEffect(() => {
    if (user) {
      profileForm.setFieldsValue({ name: user.name, email: user.email, phone: user.phone })
    }
  }, [user, profileForm])

  const onSaveProfile = async () => {
    try {
      const values = await profileForm.validateFields()
      setSaving(true)
      const data: UpdateProfileRequest = {
        name: values.name,
        email: values.email,
        phone: values.phone,
      }
      await updateProfile(data)
      message.success('资料已更新')
      await refreshUser()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setSaving(false)
    }
  }

  const onChangePwd = async () => {
    try {
      const values = await pwdForm.validateFields()
      setChanging(true)
      const data: ChangePasswordRequest = {
        oldPassword: values.oldPassword,
        newPassword: values.newPassword,
      }
      await changePassword(data)
      message.success('密码修改成功，请重新登录')
      pwdForm.resetFields()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setChanging(false)
    }
  }

  if (!user) return <Spin />

  return (
    <div>
      <h2>个人信息</h2>
      <Card style={{ marginBottom: 24 }}>
        <Descriptions column={2} bordered>
          <Descriptions.Item label="登录名">{user.username}</Descriptions.Item>
          <Descriptions.Item label="角色">{ROLE_LABEL[user.role] || user.role}</Descriptions.Item>
          <Descriptions.Item label="状态">{user.status === 1 ? '启用' : '禁用'}</Descriptions.Item>
          <Descriptions.Item label="租户 ID">{user.tenantId}</Descriptions.Item>
          <Descriptions.Item label="创建时间">
            {dayjs(user.createdAt).format('YYYY-MM-DD HH:mm')}
          </Descriptions.Item>
          <Descriptions.Item label="更新时间">
            {dayjs(user.updatedAt).format('YYYY-MM-DD HH:mm')}
          </Descriptions.Item>
        </Descriptions>
      </Card>

      <Card title="修改资料" style={{ marginBottom: 24 }}>
        <Form form={profileForm} layout="vertical" style={{ maxWidth: 480 }}>
          <Form.Item name="name" label="姓名" rules={[{ required: true, message: '请输入姓名' }]}>
            <Input />
          </Form.Item>
          <Form.Item
            name="email"
            label="邮箱"
            rules={[{ required: true, type: 'email', message: '邮箱格式不正确' }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="phone" label="手机号">
            <Input />
          </Form.Item>
          <Button type="primary" loading={saving} onClick={onSaveProfile}>
            保存
          </Button>
        </Form>
      </Card>

      <Card title="修改密码">
        <Form form={pwdForm} layout="vertical" style={{ maxWidth: 480 }}>
          <Form.Item name="oldPassword" label="原密码" rules={[{ required: true, message: '请输入原密码' }]}>
            <Input.Password />
          </Form.Item>
          <Form.Item
            name="newPassword"
            label="新密码"
            rules={[{ required: true, min: 6, message: '新密码至少 6 位' }]}
          >
            <Input.Password />
          </Form.Item>
          <Form.Item
            name="confirm"
            label="确认新密码"
            dependencies={['newPassword']}
            rules={[
              { required: true, message: '请再次输入新密码' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('newPassword') === value) {
                    return Promise.resolve()
                  }
                  return Promise.reject(new Error('两次输入不一致'))
                },
              }),
            ]}
          >
            <Input.Password />
          </Form.Item>
          <Button type="primary" loading={changing} onClick={onChangePwd}>
            修改密码
          </Button>
        </Form>
      </Card>
    </div>
  )
}
