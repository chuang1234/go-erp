import { createContext, useContext, useState, useCallback, useMemo, type ReactNode } from 'react'
import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import enUS from 'antd/locale/en_US'
import zhCNDict from './locales/zh-CN'
import enUSDict from './locales/en-US'

export type LocaleKey = 'zh-CN' | 'en-US'

const LOCALE_STORAGE_KEY = 'erp-locale'

const antdLocales = {
  'zh-CN': zhCN,
  'en-US': enUS,
}

function readInitialLocale(): LocaleKey {
  if (typeof localStorage !== 'undefined') {
    const v = localStorage.getItem(LOCALE_STORAGE_KEY)
    if (v === 'zh-CN' || v === 'en-US') return v
  }
  return 'zh-CN'
}

// 按点路径解析嵌套字典，如 'common.save' -> dict.common.save
function getByPath(dict: Record<string, unknown>, path: string): string | undefined {
  const value = path.split('.').reduce<unknown>((acc, key) => {
    if (acc && typeof acc === 'object') return (acc as Record<string, unknown>)[key]
    return undefined
  }, dict)
  return typeof value === 'string' ? value : undefined
}

function interpolate(template: string, params?: Record<string, unknown>): string {
  if (!params) return template
  return template.replace(/\{(\w+)\}/g, (_, k) => (params[k] != null ? String(params[k]) : `{${k}}`))
}

interface I18nContextValue {
  locale: LocaleKey
  setLocale: (l: LocaleKey) => void
  t: (key: string, params?: Record<string, unknown>) => string
}

const I18nContext = createContext<I18nContextValue | null>(null)

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<LocaleKey>(readInitialLocale)

  const setLocale = useCallback((l: LocaleKey) => {
    setLocaleState(l)
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(LOCALE_STORAGE_KEY, l)
    }
  }, [])

  // 按 key 取文案：优先当前语言，缺失回退到中文，再缺失回退到 key 本身（绝不空白/乱码）。
  const t = useCallback(
    (key: string, params?: Record<string, unknown>) => {
      const active = locale === 'en-US' ? enUSDict : zhCNDict
      const value = getByPath(active as Record<string, unknown>, key) ?? getByPath(zhCNDict as Record<string, unknown>, key)
      return interpolate(value ?? key, params)
    },
    [locale],
  )

  const value = useMemo<I18nContextValue>(() => ({ locale, setLocale, t }), [locale, setLocale, t])

  return (
    <I18nContext.Provider value={value}>
      <ConfigProvider locale={antdLocales[locale]}>{children}</ConfigProvider>
    </I18nContext.Provider>
  )
}

export function useI18n(): I18nContextValue {
  const ctx = useContext(I18nContext)
  if (!ctx) throw new Error('useI18n 必须在 <I18nProvider> 内使用')
  return ctx
}

// 兼容 react-i18next 的用法：const { t } = useTranslation()
export function useTranslation() {
  const { t, locale, setLocale } = useI18n()
  return {
    t,
    i18n: {
      language: locale,
      changeLanguage: (l: string) => setLocale(l as LocaleKey),
    },
  }
}
