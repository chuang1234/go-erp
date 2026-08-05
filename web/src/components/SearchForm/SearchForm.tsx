import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import {
  Form,
  Input,
  Select,
  TreeSelect,
  DatePicker,
  InputNumber,
  Switch,
  Radio,
  Button,
  Space,
} from 'antd'
import { SearchOutlined, ReloadOutlined, DownOutlined, UpOutlined } from '@ant-design/icons'
import type { Dayjs } from 'dayjs'
import { useTranslation } from '@/i18n'
import './SearchForm.less'

const { RangePicker } = DatePicker

/** 支持的搜索字段类型 */
export type SearchFieldType =
  | 'input'
  | 'select'
  | 'treeselect'
  | 'date'
  | 'dateRange'
  | 'number'
  | 'numberRange'
  | 'switch'
  | 'radio'

export interface SearchFieldOption {
  label: string
  value: string | number | boolean
}

export interface SearchField {
  /** 字段名（对应后端查询参数名；范围类字段见 rangeKeys） */
  name: string
  /** 标签文案 */
  label: string
  type: SearchFieldType
  placeholder?: string
  /** select / radio 选项 */
  options?: SearchFieldOption[]
  /** treeselect 树数据 */
  treeData?: unknown[]
  /** 是否允许清空，默认 true */
  allowClear?: boolean
  /** 控件宽度，默认 200 */
  width?: number
  /** dateRange / numberRange 时，映射为 [起始key, 结束key]；缺省为 [name+'Start', name+'End'] / [name+'Min', name+'Max'] */
  rangeKeys?: [string, string]
  /** 自定义取值转换（返回 undefined 表示忽略该字段） */
  transform?: (value: unknown) => Record<string, unknown> | undefined
}

export interface SearchFormProps {
  /** 动态字段配置（搜索条件由此引入） */
  fields: SearchField[]
  /** 初始值（与字段 name 对应；范围字段传 [start, end] 数组） */
  initialValues?: Record<string, unknown>
  /** 点击搜索回调，参数为已转换、已剔除空值的查询对象 */
  onSearch: (values: Record<string, unknown>) => void
  /** 点击重置回调（可选，不传则仅清空表单） */
  onReset?: () => void
  loading?: boolean
  /** 折叠时展示的行数，默认 1（超过的行自动收起，可手动展开）。按真实渲染宽度自适应。 */
  collapsedRows?: number
  /** 折叠时最多展示的字段数硬上限（可选），用于避免单行过宽时仍铺太多 */
  maxVisibleCount?: number
}

/** 数量区间控件：把两个 InputNumber 组合成 [min, max] 数组 */
function NumberRange({ value, onChange }: { value?: (number | null)[]; onChange?: (v: (number | null)[]) => void }) {
  const [min, max] = value || [null, null]
  return (
    <Space.Compact style={{ width: '100%' }}>
      <InputNumber
        style={{ width: '50%' }}
        value={min}
        placeholder="最小"
        onChange={(v) => onChange?.([v ?? null, max ?? null])}
      />
      <InputNumber
        style={{ width: '50%' }}
        value={max}
        placeholder="最大"
        onChange={(v) => onChange?.([min ?? null, v ?? null])}
      />
    </Space.Compact>
  )
}

/** 把表单原始值按字段类型转换成后端查询参数，并剔除空值 */
function buildQuery(fields: SearchField[], raw: Record<string, unknown>): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  for (const f of fields) {
    const v = raw[f.name]
    if (f.transform) {
      const mapped = f.transform(v)
      if (mapped) Object.assign(out, mapped)
      continue
    }
    switch (f.type) {
      case 'dateRange': {
        const keys = f.rangeKeys || [f.name + 'Start', f.name + 'End']
        if (Array.isArray(v) && (v[0] || v[1])) {
          if (v[0]) out[keys[0]] = (v[0] as Dayjs).format('YYYY-MM-DD')
          if (v[1]) out[keys[1]] = (v[1] as Dayjs).format('YYYY-MM-DD')
        }
        break
      }
      case 'numberRange': {
        const keys = f.rangeKeys || [f.name + 'Min', f.name + 'Max']
        if (Array.isArray(v)) {
          if (v[0] !== undefined && v[0] !== null && v[0] !== '') out[keys[0]] = v[0]
          if (v[1] !== undefined && v[1] !== null && v[1] !== '') out[keys[1]] = v[1]
        }
        break
      }
      case 'date': {
        if (v) out[f.name] = (v as Dayjs).format('YYYY-MM-DD')
        break
      }
      default: {
        if (v === undefined || v === null || v === '' || (Array.isArray(v) && v.length === 0)) break
        out[f.name] = v
      }
    }
  }
  return out
}

/** 判断字段值是否已填写（用于折叠区已填提示） */
function isFilled(v: unknown): boolean {
  if (v === undefined || v === null || v === '') return false
  if (Array.isArray(v)) return v.some((x) => x !== undefined && x !== null && x !== '')
  return true
}

export function SearchForm({
  fields,
  initialValues,
  onSearch,
  onReset,
  loading,
  collapsedRows = 1,
  maxVisibleCount,
}: SearchFormProps) {
  const { t } = useTranslation()
  const [form] = Form.useForm()
  const [expanded, setExpanded] = useState(false)
  // 折叠时实际展示的字段数（由测量得出，初始为全部）
  const [visibleCount, setVisibleCount] = useState(fields.length)
  // 测量阶段：临时展示全部字段以计算首行容量，避免隐藏字段宽度无法测量
  const [measuring, setMeasuring] = useState(true)
  // 被折叠且已填写值的字段数（用于展开按钮提示）
  const [hiddenActive, setHiddenActive] = useState(0)
  const containerRef = useRef<HTMLDivElement>(null)

  // 初始值回填
  useEffect(() => {
    if (initialValues) form.setFieldsValue(initialValues)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [initialValues])

  // 字段变化时重新测量
  useEffect(() => {
    setMeasuring(true)
  }, [fields])

  // 容器尺寸变化时重新测量
  useEffect(() => {
    const el = containerRef.current
    if (!el) return
    const ro = new ResizeObserver(() => setMeasuring(true))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  // 测量首 collapsedRows 行能容纳多少字段
  useLayoutEffect(() => {
    if (!measuring) return
    const el = containerRef.current
    if (!el) return
    const items = Array.from(el.querySelectorAll<HTMLElement>('[data-search-item]'))
    if (items.length === 0) {
      setMeasuring(false)
      return
    }
    // 按出现顺序收集每一行的 top（offsetTop 相同的视为同一行）
    const rowTops: number[] = []
    for (const it of items) {
      const top = it.offsetTop
      if (rowTops.length === 0 || rowTops[rowTops.length - 1] !== top) rowTops.push(top)
    }
    const limitTop = rowTops[Math.min(collapsedRows, rowTops.length) - 1]
    let count = 0
    for (const it of items) {
      if (it.offsetTop <= limitTop) count++
      else break
    }
    if (maxVisibleCount && count > maxVisibleCount) count = maxVisibleCount
    setVisibleCount(Math.max(1, count))

    // 同步计算被折叠区已填条件数
    const vals = form.getFieldsValue(true)
    const ha = fields
      .slice(Math.max(1, count))
      .filter((f) => isFilled(vals[f.name])).length
    setHiddenActive(ha)

    setMeasuring(false)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [measuring, collapsedRows, maxVisibleCount])

  const collapsible = fields.length > visibleCount
  const hiddenFieldNames = new Set(
    collapsible && !expanded ? fields.slice(visibleCount).map((f) => f.name) : [],
  )

  const handleSearch = () => {
    const raw = form.getFieldsValue(true)
    onSearch(buildQuery(fields, raw))
  }

  const handleReset = () => {
    form.resetFields()
    onReset?.()
    onSearch({})
  }

  const handleValuesChange = () => {
    if (!collapsible || expanded) {
      setHiddenActive(0)
      return
    }
    const vals = form.getFieldsValue(true)
    const ha = fields.slice(visibleCount).filter((f) => isFilled(vals[f.name])).length
    setHiddenActive(ha)
  }

  const renderControl = (f: SearchField) => {
    const allowClear = f.allowClear !== false
    const w = f.width ?? 200
    switch (f.type) {
      case 'input':
        return <Input allowClear={allowClear} placeholder={f.placeholder} style={{ width: w }} />
      case 'select':
        return (
          <Select
            allowClear={allowClear}
            showSearch
            optionFilterProp="label"
            placeholder={f.placeholder}
            options={f.options}
            style={{ width: w }}
          />
        )
      case 'treeselect':
        return (
          <TreeSelect
            allowClear={allowClear}
            showSearch
            treeNodeFilterProp="title"
            treeDefaultExpandAll
            placeholder={f.placeholder}
            treeData={f.treeData as never}
            style={{ width: w }}
          />
        )
      case 'date':
        return <DatePicker style={{ width: w }} placeholder={f.placeholder} />
      case 'dateRange':
        return <RangePicker style={{ width: w }} />
      case 'number':
        return <InputNumber style={{ width: w }} placeholder={f.placeholder} />
      case 'numberRange':
        return <NumberRange />
      case 'switch':
        return <Switch checkedChildren={t('common.on')} unCheckedChildren={t('common.off')} />
      case 'radio':
        return <Radio.Group optionType="button" buttonStyle="solid" options={f.options} />
      default:
        return <Input allowClear={allowClear} placeholder={f.placeholder} style={{ width: w }} />
    }
  }

  return (
    <div className="search-form-wrap" ref={containerRef}>
      <Form
        form={form}
        layout="inline"
        className="search-form"
        onFinish={handleSearch}
        onValuesChange={handleValuesChange}
      >
        {fields.map((f) => {
          const hidden = !measuring && hiddenFieldNames.has(f.name)
          return (
            <div
              key={f.name}
              className="search-form-item-wrap"
              data-search-item
              style={hidden ? { display: 'none' } : undefined}
            >
              <Form.Item name={f.name} label={f.label} className="search-form-item">
                {renderControl(f)}
              </Form.Item>
            </div>
          )
        })}
        <Form.Item className="search-form-item search-form-actions" data-search-actions>
          <Space>
            <Button type="primary" htmlType="submit" icon={<SearchOutlined />} loading={loading}>
              {t('common.search')}
            </Button>
            <Button icon={<ReloadOutlined />} onClick={handleReset}>
              {t('common.reset')}
            </Button>
            {collapsible && (
              <Button type="link" onClick={() => setExpanded((e) => !e)}>
                {expanded
                  ? t('common.collapse')
                  : `${t('common.expand')}${hiddenActive ? ` (${hiddenActive})` : ''}`}
                {expanded ? <UpOutlined /> : <DownOutlined />}
              </Button>
            )}
          </Space>
        </Form.Item>
      </Form>
    </div>
  )
}

export default SearchForm
