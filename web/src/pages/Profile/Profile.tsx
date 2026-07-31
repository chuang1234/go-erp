import { useEffect, useState } from 'react'
import { Card, Form, Input, Button, message, Descriptions, Spin } from 'antd'
import { useAuth } from '@/store/AuthContext'
import { updateProfile, changePassword } from '@/api'
import type { UpdateProfileRequest, ChangePasswordRequest } from '@/types'
import { useTranslation } from '@/i18n'
import dayjs from 'dayjs'
import './Profile.less'

const ROLE_LABEL: Record<string, string> = { admin: 'role.admin', manager: 'role.manager', staff: 'role.staff' }

export default function Profile() {
  const { user, refreshUser } = useAuth()
  const { t } = useTranslation()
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
      message.success(t('profile.profileUpdated'))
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
      message.success(t('profile.passwordChanged'))
      pwdForm.resetFields()
    } catch (e: unknown) {
      if (e instanceof Error) message.error(e.message)
    } finally {
      setChanging(false)
    }
  }

  if (!user) return <Spin />

  return (
    <div className="profile-page">
      <h2 className="page-title">{t('menu.profile')}</h2>
      <Card className="card-gap">
        <Descriptions column={2} bordered>
          <Descriptions.Item label={t('profile.loginName')}>{user.username}</Descriptions.Item>
          <Descriptions.Item label={t('common.role')}>{t(ROLE_LABEL[user.role] || user.role)}</Descriptions.Item>
          <Descriptions.Item label={t('common.status')}>{user.status === 1 ? t('common.enabled') : t('common.disabled')}</Descriptions.Item>
          <Descriptions.Item label={t('profile.tenantId')}>{user.tenantId}</Descriptions.Item>
          <Descriptions.Item label={t('common.createdAt')}>
            {dayjs(user.createdAt).format('YYYY-MM-DD HH:mm')}
          </Descriptions.Item>
          <Descriptions.Item label={t('common.updatedAt')}>
            {dayjs(user.updatedAt).format('YYYY-MM-DD HH:mm')}
          </Descriptions.Item>
        </Descriptions>
      </Card>

      <Card title={t('profile.editProfile')} className="card-gap">
        <Form form={profileForm} layout="vertical" className="profile-form">
          <Form.Item name="name" label={t('common.personName')} rules={[{ required: true, message: t('common.pleaseEnterPersonName') }]}>
            <Input />
          </Form.Item>
          <Form.Item
            name="email"
            label={t('common.email')}
            rules={[{ required: true, type: 'email', message: t('common.emailInvalid') }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="phone" label={t('common.phone')}>
            <Input />
          </Form.Item>
          <Button type="primary" loading={saving} onClick={onSaveProfile}>
            {t('common.save')}
          </Button>
        </Form>
      </Card>

      <Card title={t('profile.changePassword')}>
        <Form form={pwdForm} layout="vertical" className="profile-form">
          <Form.Item name="oldPassword" label={t('profile.oldPassword')} rules={[{ required: true, message: t('profile.oldPasswordRequired') }]}>
            <Input.Password />
          </Form.Item>
          <Form.Item
            name="newPassword"
            label={t('profile.newPassword')}
            rules={[{ required: true, min: 6, message: t('profile.newPasswordMin') }]}
          >
            <Input.Password />
          </Form.Item>
          <Form.Item
            name="confirm"
            label={t('profile.confirmPassword')}
            dependencies={['newPassword']}
            rules={[
              { required: true, message: t('profile.confirmPasswordRequired') },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('newPassword') === value) {
                    return Promise.resolve()
                  }
                  return Promise.reject(new Error(t('profile.passwordMismatch')))
                },
              }),
            ]}
          >
            <Input.Password />
          </Form.Item>
          <Button type="primary" loading={changing} onClick={onChangePwd}>
            {t('profile.changePassword')}
          </Button>
        </Form>
      </Card>
    </div>
  )
}
