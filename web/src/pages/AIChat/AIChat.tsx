import { useRef, useState, useEffect, type ReactNode } from 'react'
import { Avatar, Button, Collapse, Input, Spin, Table, Typography, Popconfirm } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { RobotOutlined, SendOutlined, UserOutlined, DeleteOutlined } from '@ant-design/icons'
import { useTranslation } from '@/i18n'
import { useAuth } from '@/store/AuthContext'
import { askAI, type NlqResult, type ChatTurn } from '@/api/ai'
import Markdown from './Markdown'
import './AIChat.less'

const { Title, Text, Paragraph } = Typography

type ChatMsg = {
  id: number
  role: 'user' | 'ai'
  content: string
  result?: NlqResult
}

// 持久化相关常量
const HISTORY_KEY_PREFIX = 'ai_chat_history_'
const MAX_STORED = 200 // 本地最多保存的条数
const MAX_LOADED = 20 // 打开聊天时加载的最近条数
const MAX_CONTEXT = 20 // 发给模型作为上下文的最近轮数

function storageKey(tenantId?: number | null) {
  return HISTORY_KEY_PREFIX + (tenantId ?? 'default')
}

type StoredMsg = { role: 'user' | 'ai'; content: string; result?: NlqResult }

function loadMessages(tenantId: number | null | undefined): ChatMsg[] {
  try {
    const raw = localStorage.getItem(storageKey(tenantId))
    if (!raw) return []
    const arr = JSON.parse(raw) as StoredMsg[]
    return arr.slice(-MAX_LOADED).map((m, i) => ({ ...m, id: i + 1 }))
  } catch {
    return []
  }
}

function saveMessages(tenantId: number | null | undefined, msgs: ChatMsg[]) {
  try {
    const toStore = msgs
      .slice(-MAX_STORED)
      .map(({ role, content, result }) => ({ role, content, result }))
    localStorage.setItem(storageKey(tenantId), JSON.stringify(toStore))
  } catch {
    // 忽略写入失败（如存储已满 / 隐私模式）
  }
}

export default function AIChat() {
  const { t } = useTranslation()
  const tenant = useAuth().user?.tenantId

  const [messages, setMessages] = useState<ChatMsg[]>(() => loadMessages(tenant))
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const listRef = useRef<HTMLDivElement>(null)
  const idRef = useRef(messages.length)
  const loadedKey = useRef<number | null | undefined>(tenant)

  const examples = [
    t('ai.exampleSales'),
    t('ai.exampleStock'),
    t('ai.exampleTop'),
    t('ai.exampleWarehouse'),
    t('ai.exampleRecentOrders'),
  ]

  // 登录租户变化时切换对应的历史记录
  useEffect(() => {
    if (tenant !== loadedKey.current) {
      loadedKey.current = tenant
      const loaded = loadMessages(tenant)
      setMessages(loaded)
      idRef.current = loaded.length
    }
  }, [tenant])

  // 任一消息变化都持久化到本地（按租户隔离）
  useEffect(() => {
    saveMessages(tenant, messages)
  }, [messages, tenant])

  useEffect(() => {
    listRef.current?.scrollTo({ top: listRef.current.scrollHeight, behavior: 'smooth' })
  }, [messages, loading])

  const send = async (text: string) => {
    const q = text.trim()
    if (!q || loading) return
    const userMsg: ChatMsg = { id: ++idRef.current, role: 'user', content: q }
    // 把既有对话作为上下文（最近 MAX_CONTEXT 轮）一并交给模型，含持久化历史
    const history: ChatTurn[] = messages
      .map((m) => ({
        role: m.role === 'ai' ? ('assistant' as const) : ('user' as const),
        content: m.content,
      }))
      .slice(-MAX_CONTEXT)
    setMessages((prev) => [...prev, userMsg])
    setInput('')
    setLoading(true)
    try {
      const res = await askAI(q, history)
      const aiMsg: ChatMsg = {
        id: ++idRef.current,
        role: 'ai',
        content: res.data.answer,
        result: res.data,
      }
      setMessages((prev) => [...prev, aiMsg])
    } catch (e) {
      const msg = (e as Error)?.message || ''
      const unavailable = /404|Ollama|nlq|not enabled|未启用/i.test(msg)
      const aiMsg: ChatMsg = {
        id: ++idRef.current,
        role: 'ai',
        // 未启用 / 路由不存在时给出明确的开启引导，而非原始错误
        content: unavailable ? t('ai.serviceUnavailable') : `${msg}\n\n${t('ai.serviceUnavailable')}`,
      }
      setMessages((prev) => [...prev, aiMsg])
    } finally {
      setLoading(false)
    }
  }

  const clearHistory = () => {
    setMessages([])
    idRef.current = 0
    try {
      localStorage.removeItem(storageKey(tenant))
    } catch {
      /* 忽略 */
    }
  }

  const renderDataCollapse = (result: NlqResult) => {
    const columns: ColumnsType<Record<string, unknown>> = (result.columns ?? []).map((c) => ({
      title: c,
      dataIndex: c,
      key: c,
      ellipsis: true,
      render: (v: unknown) => (v === null || v === undefined ? '-' : String(v)),
    }))
    const rows = result.rows ?? []
    const items: Array<{ key: string; label: string; children: ReactNode }> = []
    if (rows.length > 0) {
      items.push({
        key: 'data',
        label: t('ai.dataSection'),
        children: (
          <Table
            size="small"
            rowKey={(_, i) => String(i)}
            columns={columns}
            dataSource={rows}
            pagination={{ pageSize: 10, hideOnSinglePage: true }}
            scroll={{ x: 'max-content' }}
          />
        ),
      })
    } else {
      items.push({
        key: 'data',
        label: t('ai.dataSection'),
        children: <Text type="secondary">{t('ai.noData')}</Text>,
      })
    }
    if (result.sql) {
      items.push({
        key: 'sql',
        label: t('ai.sqlLabel'),
        children: <pre className="sql-pre">{result.sql}</pre>,
      })
    }
    // 既无数据也无 SQL（例如未匹配到模板）时不渲染折叠面板，避免空面板
    if (items.length === 0) return null
    return (
      <Collapse className="chat-collapse" size="small" items={items} />
    )
  }

  return (
    <div className="ai-chat-page">
      <div className="chat-header">
        <div className="chat-header-main">
          <Title level={4} className="chat-title">
            {t('ai.title')}
          </Title>
          {messages.length > 0 && (
            <Popconfirm
              title={t('ai.clearConfirm')}
              okText={t('common.ok')}
              cancelText={t('common.cancel')}
              onConfirm={clearHistory}
            >
              <Button size="small" type="text" danger icon={<DeleteOutlined />}>
                {t('ai.clearHistory')}
              </Button>
            </Popconfirm>
          )}
        </div>
        <Text type="secondary">{t('ai.subtitle')}</Text>
      </div>

      <div className="chat-messages" ref={listRef}>
        {messages.length === 0 ? (
          <div className="chat-empty">
            <RobotOutlined className="chat-empty-icon" />
            <div className="chat-empty-title">{t('ai.emptyTitle')}</div>
            <Paragraph type="secondary" className="chat-empty-hint">
              {t('ai.emptyHint')}
            </Paragraph>
            <div className="chat-examples">
              <Text type="secondary" className="chat-examples-label">
                {t('ai.examplesTitle')}
              </Text>
              <div>
                {examples.map((ex) => (
                  <Button key={ex} size="small" className="example-btn" onClick={() => send(ex)}>
                    {ex}
                  </Button>
                ))}
              </div>
            </div>
          </div>
        ) : (
          <>
            {messages.map((m) => (
              <div key={m.id} className={`msg-row ${m.role}`}>
                <Avatar
                  className="msg-avatar"
                  icon={m.role === 'user' ? <UserOutlined /> : <RobotOutlined />}
                />
                <div className="msg-body">
                  <div className={`msg-bubble ${m.role}`}>
                    {m.role === 'ai' ? (
                      <Markdown content={m.content} />
                    ) : (
                      <span className="msg-text">{m.content}</span>
                    )}
                  </div>
                  {m.role === 'ai' && m.result && (
                    <div className="msg-detail">{renderDataCollapse(m.result)}</div>
                  )}
                </div>
              </div>
            ))}
            {loading && (
              <div className="msg-row ai">
                <Avatar className="msg-avatar" icon={<RobotOutlined />} />
                <div className="msg-body">
                  <div className="msg-bubble ai">
                    <Spin size="small" />
                    <span className="msg-text" style={{ marginLeft: 8 }}>
                      {t('ai.sending')}
                    </span>
                  </div>
                </div>
              </div>
            )}
          </>
        )}
      </div>

      <div className="chat-input-area">
        <Input.TextArea
          className="chat-input"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder={t('ai.inputPlaceholder')}
          autoSize={{ minRows: 1, maxRows: 4 }}
          onPressEnter={(e) => {
            if (!e.shiftKey) {
              e.preventDefault()
              send(input)
            }
          }}
        />
        <Button type="primary" icon={<SendOutlined />} loading={loading} onClick={() => send(input)}>
          {t('ai.send')}
        </Button>
      </div>
    </div>
  )
}
