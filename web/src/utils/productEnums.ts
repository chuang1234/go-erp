// 商品单位 / 货币 枚举常量（前端下拉选择，存入后端的是 code）。
// 单位与货币的展示文案走 i18n（labelKey），由调用方用 t() 翻译。

// 商品单位枚举：value 为存库的 code。
export const PRODUCT_UNITS = [
  { code: 'PIECE', labelKey: 'product.unitPiece' },
  { code: 'BOX', labelKey: 'product.unitBox' },
  { code: 'PACK', labelKey: 'product.unitPack' },
  { code: 'SET', labelKey: 'product.unitSet' },
  { code: 'PAIR', labelKey: 'product.unitPair' },
  { code: 'KG', labelKey: 'product.unitKg' },
  { code: 'GRAM', labelKey: 'product.unitGram' },
  { code: 'METER', labelKey: 'product.unitMeter' },
  { code: 'LITER', labelKey: 'product.unitLiter' },
] as const

export type ProductUnitCode = (typeof PRODUCT_UNITS)[number]['code']

// 货币枚举：value 为存库的 code；symbol 用于价格展示。
export const PRODUCT_CURRENCIES = [
  { code: 'CNY', labelKey: 'product.currencyCNY', symbol: '¥' },
  { code: 'USD', labelKey: 'product.currencyUSD', symbol: '$' },
  { code: 'EUR', labelKey: 'product.currencyEUR', symbol: '€' },
  { code: 'HKD', labelKey: 'product.currencyHKD', symbol: 'HK$' },
  { code: 'JPY', labelKey: 'product.currencyJPY', symbol: '¥' },
  { code: 'GBP', labelKey: 'product.currencyGBP', symbol: '£' },
] as const

export type ProductCurrencyCode = (typeof PRODUCT_CURRENCIES)[number]['code']

// 单位 code -> 展示标签（旧数据若存的是任意文本则原样返回）。
export function unitLabel(t: (k: string) => string, code?: string): string {
  if (!code) return ''
  const u = PRODUCT_UNITS.find((x) => x.code === code)
  return u ? t(u.labelKey) : code
}

// 货币 code -> 符号（未知货币回退 ¥）。
const CURRENCY_SYMBOL: Record<string, string> = Object.fromEntries(
  PRODUCT_CURRENCIES.map((c) => [c.code, c.symbol]),
)

// 格式化商品价格：¥1,200.00 / $1,200.00 / €1,200.00
export function formatProductPrice(price: number, currency?: string): string {
  const symbol = (currency && CURRENCY_SYMBOL[currency]) || '¥'
  return `${symbol}${price.toFixed(2)}`
}

// 商品（SPU/SKU）状态枚举：字符串 code，避免 int 零值陷阱。
export const PRODUCT_STATUS = [
  { code: 'on_sale', labelKey: 'product.statusOnSale', color: 'green' },
  { code: 'off_shelf', labelKey: 'product.statusOffShelf', color: 'red' },
  { code: 'draft', labelKey: 'product.statusDraft', color: 'default' },
] as const

export type ProductStatusCode = (typeof PRODUCT_STATUS)[number]['code']

// 状态 code -> 展示标签
export function statusLabel(t: (k: string) => string, code?: string): string {
  const s = PRODUCT_STATUS.find((x) => x.code === code)
  return s ? t(s.labelKey) : (code ?? '')
}

// 状态 code -> antd Tag 颜色
export function statusColor(code?: string): string {
  const s = PRODUCT_STATUS.find((x) => x.code === code)
  return s ? s.color : 'default'
}
