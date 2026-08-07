// 统一响应结构（与后端 pkg/response 对应）
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data?: T
}

// 分页响应结构（与后端 PageResult 对应）
export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  size: number
}

// 令牌对
export interface TokenResponse {
  accessToken: string
  refreshToken: string
  expiresAt: number // 毫秒时间戳
  tokenType: string // Bearer
}

// 对外用户视图（与后端 SafeUser 对应，不含密码）
export interface SafeUser {
  id: number
  tenantId: number
  username: string
  name: string
  email: string
  phone: string
  role: string // admin | manager | staff
  status: number // 1:启用 0:禁用
  createdAt: string
  updatedAt: string
}

export interface LoginResponse {
  token: TokenResponse
  user: SafeUser
}

export interface RegisterRequest {
  companyName: string
  companyCode: string
  adminUsername: string
  adminPassword: string
  adminName: string
  adminEmail: string
  adminPhone?: string
}

export interface LoginRequest {
  username: string
  password: string
}

export interface CreateUserRequest {
  username: string
  password: string
  name: string
  email: string
  phone?: string
  role?: string
  status?: number
}

export interface UpdateUserRequest {
  name?: string
  email?: string
  phone?: string
  role?: string
  status?: number
}

export interface UpdateProfileRequest {
  name?: string
  email?: string
  phone?: string
}

export interface ChangePasswordRequest {
  oldPassword: string
  newPassword: string
}

// ---------- 仓库 ----------
export interface Warehouse {
  id: number
  tenantId: number
  name: string
  code: string
  location: string
  contact: string
  salesRegions: string // 逗号分隔的销售区域，如 "华东,华南"，空=不限
  status: number // 1:启用 0:停用
  createdAt: string
  updatedAt: string
}

export interface CreateWarehouseRequest {
  name: string
  code?: string
  location?: string
  contact?: string
  salesRegions?: string
  status?: number
}

export interface UpdateWarehouseRequest {
  name?: string
  code?: string
  location?: string
  contact?: string
  salesRegions?: string
  status?: number
}

// ---------- 商品目录 ----------
export interface Category {
  id: number
  tenantId: number
  name: string
  parentId: number
  sort: number
  status: string // enabled | disabled（字符串枚举，避免零值陷阱）
  createdAt: string
  updatedAt: string
}

export interface CreateCategoryRequest {
  name: string
  parentId?: number
  sort?: number
  status?: string
}

export interface UpdateCategoryRequest {
  name?: string
  parentId?: number
  sort?: number
  status?: string
}

// ---------- 客户 ----------
export interface Customer {
  id: number
  tenantId: number
  name: string
  code: string
  contact: string
  phone: string
  email: string
  address: string
  region: string
  remark: string
  status: number // 1:正常 0:停用
  createdAt: string
  updatedAt: string
}

export interface CreateCustomerRequest {
  name: string
  code?: string
  contact?: string
  phone?: string
  email?: string
  address?: string
  region?: string
  remark?: string
  status?: number
}

export interface UpdateCustomerRequest {
  name?: string
  code?: string
  contact?: string
  phone?: string
  email?: string
  address?: string
  region?: string
  remark?: string
  status?: number
}

// ---------- 商品 SPU / SKU ----------

// 规格键值对（SKU 快照与建品输入），如 { name: '颜色', value: '黑' }。
export interface SpecKV {
  name: string
  value: string
}

// 商品（SPU：同款聚合，具体可卖单元见 ProductSku）。
// 单价/条码/安全库存等「随变体变化」的字段已下沉到 ProductSku，SPU 只承载共性信息。
export interface Product {
  id: number
  tenantId: number
  name: string
  categoryId: number
  categoryName: string // 展示用
  brand: string
  unit: string
  image: string
  description: string
  status: string // draft | on_sale | off_shelf（字符串枚举，避免零值陷阱）
  totalStock: number // 全仓库总库存（聚合）
  warehouseIds: number[] // 归属仓库（显式关联）
  warehouseNames: string[] // 展示用仓库名
  skuCount: number // SKU 数量（聚合）
  createdAt: string
  updatedAt: string
}

// 商品具体可卖单元（SKU）。库存、价格、条码均挂在 SKU 维度。
export interface ProductSku {
  id: number
  tenantId: number
  productId: number
  productName: string
  skuCode: string
  specSnapshot: string // 规格组合 JSON 冗余，如 [{"name":"颜色","value":"黑"}]
  price: number
  costPrice: number
  currency: string
  warningThreshold: number // 安全库存阈值（<=0 表示不预警）
  barcode: string
  status: string // draft | on_sale | off_shelf
  createdAt: string
  updatedAt: string
}

// 商品规格维度（如「颜色」「尺寸」），隶属于某个 SPU。
export interface ProductSpec {
  id: number
  tenantId: number
  productId: number
  name: string
  values: string[] // 该维度下的取值列表（如 红/蓝/黑）
  sort: number
  createdAt: string
  updatedAt: string
}

// SPU 详情（表头 + 规格维度 + SKU 列表），供详情接口返回。
export interface ProductDetail {
  id: number
  tenantId: number
  name: string
  categoryId: number
  categoryName: string
  brand: string
  unit: string
  image: string
  description: string
  status: string
  totalStock: number
  warehouseIds: number[]
  warehouseNames: string[]
  skuCount: number
  createdAt: string
  updatedAt: string
  specs: ProductSpec[]
  skus: ProductSku[]
}

// 创建商品时某一个 SKU 的输入（前端计算笛卡尔积后逐条填价）。
export interface CreateSkuInput {
  skuCode: string
  specs?: SpecKV[]
  price?: number
  costPrice?: number
  currency?: string
  barcode?: string
  warningThreshold?: number
  status?: string
}

// 更新指定 SKU（各字段可选）。
export interface UpdateSkuInput {
  skuCode?: string
  specs?: SpecKV[]
  price?: number
  costPrice?: number
  currency?: string
  barcode?: string
  warningThreshold?: number
  status?: string
}

// 给已有 SPU 新增一个规格维度（含若干取值）。
export interface AddSpecInput {
  name: string
  values: string[]
  sort?: number
}

export interface CreateProductRequest {
  name: string
  categoryId?: number
  brand?: string
  unit?: string
  image?: string
  description?: string
  status?: string
  warehouseIds?: number[] // 归属仓库（显式关联），选填
  skus: CreateSkuInput[] // 至少一个 SKU（单品即一个无规格 SKU）
}

export interface UpdateProductRequest {
  name?: string
  categoryId?: number
  brand?: string
  unit?: string
  image?: string
  description?: string
  status?: string
  warehouseIds?: number[] // 归属仓库（显式关联），传则整体替换
}

// ---------- 库存 ----------
export interface InventoryView {
  warehouseId: number
  warehouseName: string
  productId: number
  productName: string
  skuId: number
  skuCode: string
  specs: string // 规格组合 JSON 冗余
  quantity: number // 可用库存
  lockedQuantity: number // 锁定（预留）库存
  updatedAt: string
}

export interface InventoryHistoryView {
  id: number
  warehouseId: number
  warehouseName: string
  productId: number
  productName: string
  skuId: number
  skuCode: string
  specs: string // 规格组合 JSON 冗余
  changeType: string // stock_in | stock_out | adjust | transfer | reserve | release | return
  changeQty: number // 可用库存变动（正=增加 负=减少）
  beforeQty: number
  afterQty: number
  beforeLocked: number
  afterLocked: number
  refType: string // order | manual | adjust | purchase
  refId: number
  remark: string
  operatorId: number
  createdAt: string
}

export interface CreateInventoryRequest {
  warehouseId: number
  productId: number
  skuId: number
  quantity: number // 变动数量（正=增加 负=减少）
  changeType?: string // stock_in | adjust
  remark?: string
}

// 仓库间调拨（管理员 / 经理）
export interface TransferInventoryRequest {
  fromWarehouseId: number // 源仓库
  toWarehouseId: number // 目标仓库
  productId: number
  skuId: number
  quantity: number // 转移数量（必须 > 0）
  remark?: string
}

// 调拨历史记录（后端 InventoryTransfer 视图）
export interface TransferHistoryView {
  id: number
  fromWarehouseId: number
  fromWarehouseName: string
  toWarehouseId: number
  toWarehouseName: string
  productId: number
  productName: string
  skuId: number
  skuCode: string
  specs: string // 规格组合 JSON 冗余
  quantity: number
  remark: string
  operatorId: number
  operatorName: string
  createdAt: string
}

// 调拨历史查询参数
export interface ListTransferQuery extends ListQuery {
  fromWarehouseId?: number
  toWarehouseId?: number
  productId?: number
  skuId?: number
  createdAtStart?: string
  createdAtEnd?: string
}

// ---------- 订单 ----------
export interface OrderItem {
  id: number
  tenantId: number
  orderId: number
  productId: number
  productName: string
  skuId: number
  skuCode: string
  specs: string
  quantity: number
  unitPrice: number
  amount: number
  createdAt: string
}

export interface Order {
  id: number
  tenantId: number
  orderNo: string
  warehouseId: number
  region: string
  customerId: number
  customerName: string
  customerPhone: string
  status: string
  totalAmount: number
  remark: string
  createdBy: number
  createdAt: string
  updatedAt: string
  items: OrderItem[]
}

export interface OrderItemInput {
  productId: number
  skuId: number
  quantity: number
}

export interface CreateOrderRequest {
  warehouseId: number
  region: string
  customerId: number
  remark?: string
  items: OrderItemInput[]
}

export interface UpdateOrderStatusRequest {
  status: string
}

// ---------- 订单修改历史 ----------
export interface OrderHistory {
  id: number
  tenantId: number
  orderId: number
  orderNo: string
  opType: string // create | status_change | cancel | delete | update_remark
  opBy: number
  opByName: string
  before: string // 变更前快照(JSON)
  after: string // 变更后快照(JSON)
  changes: string // 变更明细(JSON)
  remark: string
  createdAt: string
}

export interface ListOrderHistoryQuery extends ListQuery {
  orderId?: number
  orderNo?: string
  opType?: string
}

// 订单操作类型：text 为 i18n key（由 t() 翻译），color 为 antd Tag 颜色
export const ORDER_OP_LABEL: Record<string, { text: string; color: string }> = {
  create: { text: 'order.history.opCreate', color: 'green' },
  status_change: { text: 'order.history.opStatusChange', color: 'blue' },
  cancel: { text: 'order.history.opCancel', color: 'red' },
  delete: { text: 'order.history.opDelete', color: 'volcano' },
  update_remark: { text: 'order.history.opUpdateRemark', color: 'default' },
}

// 销售区域选项（与后端 model.SalesRegionsAll 保持一致）
export const SALES_REGIONS = ['华北', '东北', '华东', '华中', '华南', '西南', '西北']

// 库存变动类型：text 为 i18n key（由 t() 翻译），color 为 antd Tag 颜色
export const INV_CHANGE_LABEL: Record<string, { text: string; color: string }> = {
  stock_in: { text: 'inventory.stockIn', color: 'green' },
  stock_out: { text: 'inventory.stockOut', color: 'red' },
  adjust: { text: 'inventory.adjust', color: 'blue' },
  transfer: { text: 'inventory.transfer', color: 'purple' },
  reserve: { text: 'inventory.reserve', color: 'orange' },
  release: { text: 'inventory.release', color: 'cyan' },
  return: { text: 'inventory.returnRestock', color: 'magenta' },
}

// 通用分页查询参数
export interface ListQuery {
  page?: number
  size?: number
  order?: string
}

// ---------- 供应商 ----------
export interface Supplier {
  id: number
  tenantId: number
  name: string
  code: string
  contact: string
  phone: string
  email: string
  address: string
  remark: string
  status: number // 1:正常 0:停用
  createdAt: string
  updatedAt: string
}

export interface CreateSupplierRequest {
  name: string
  code?: string
  contact?: string
  phone?: string
  email?: string
  address?: string
  remark?: string
  status?: number
}

export interface UpdateSupplierRequest {
  name?: string
  code?: string
  contact?: string
  phone?: string
  email?: string
  address?: string
  remark?: string
  status?: number
}

// ---------- 采购单 ----------
export interface PurchaseOrderItem {
  id: number
  tenantId: number
  purchaseOrderId: number
  productId: number
  productName: string
  skuId: number
  skuCode: string
  specs: string
  quantity: number
  unitPrice: number
  amount: number
  createdAt: string
}

export interface PurchaseOrder {
  id: number
  tenantId: number
  orderNo: string
  supplierId: number
  supplierName: string // 建单时供应商名快照
  warehouseId: number
  status: string // pending | completed | cancelled
  totalAmount: number
  remark: string
  createdBy: number
  createdAt: string
  updatedAt: string
  items: PurchaseOrderItem[]
}

export interface PurchaseOrderItemInput {
  productId: number
  skuId: number
  quantity: number
  unitPrice: number
}

export interface CreatePurchaseOrderRequest {
  supplierId: number
  warehouseId: number
  remark?: string
  items: PurchaseOrderItemInput[]
}

export interface UpdatePurchaseStatusRequest {
  status: string
}

// ---------- 仪表盘 ----------
export interface LowStockItem {
  productId: number
  name: string
  skuCode: string
  availableStock: number // 可用库存（不含锁定）
  warningThreshold: number // 安全库存阈值（0 表示未设置）
  level: string // "out" 缺货 | "low" 低于安全库存
}

export interface DashboardStats {
  productTotal: number
  productOnSale: number
  customerTotal: number
  supplierTotal: number
  warehouseTotal: number
  orderTotal: number
  orderProcessing: number // 进行中订单（待确认/已确认/已发货）
  orderThisMonth: number
  salesThisMonth: number // 本月销售额
  purchaseTotal: number // 采购总额（已入库）
  purchaseThisMonth: number // 本月采购额（已入库）
  lowStockCount: number
  lowStockItems: LowStockItem[]
  // 图表聚合
  orderStatusStats: StatusCount[] // 订单状态分布
  categoryStats: NameCount[] // 各分类商品数量
  customerTrend: MonthCount[] // 近 6 个月新增客户数
  monthLabel: string // 形如 "2026年07月"
}

// 图表聚合基础结构
export interface NameCount {
  name: string
  count: number
}
export interface StatusCount {
  status: string
  count: number
}
export interface MonthCount {
  month: string // 形如 "2026-02"
  count: number
}

// ---------- 财务：应收应付 ----------
export interface Receivable {
  id: number
  tenantId: number
  customerId: number
  customerName: string
  sourceType: string // order | manual
  sourceId: number
  invoiceNo: string
  amount: number
  paidAmount: number
  outstanding: number
  dueDate: string // yyyy-MM-dd
  status: string // pending | partial | paid | overdue
  remark: string
  createdAt: string
  updatedAt: string
}

export interface CreateReceivableRequest {
  customerId: number
  invoiceNo?: string
  amount: number
  dueDate?: string
  sourceType?: string
  sourceId?: number
  remark?: string
}

export interface UpdateReceivableRequest {
  customerId?: number
  invoiceNo?: string
  amount?: number
  dueDate?: string
  status?: string
  remark?: string
}

export interface RecordReceiptRequest {
  amount: number
  method?: string
  receivedAt?: string
  remark?: string
}

export interface Payable {
  id: number
  tenantId: number
  supplierId: number
  supplierName: string
  sourceType: string // purchase | manual
  sourceId: number
  invoiceNo: string
  amount: number
  paidAmount: number
  outstanding: number
  dueDate: string
  status: string // pending | partial | paid | overdue
  remark: string
  createdAt: string
  updatedAt: string
}

export interface CreatePayableRequest {
  supplierId: number
  invoiceNo?: string
  amount: number
  dueDate?: string
  sourceType?: string
  sourceId?: number
  remark?: string
}

export interface UpdatePayableRequest {
  supplierId?: number
  invoiceNo?: string
  amount?: number
  dueDate?: string
  status?: string
  remark?: string
}

export interface RecordPaymentRequest {
  amount: number
  method?: string
  paidAt?: string
  remark?: string
}

export interface Receipt {
  id: number
  tenantId: number
  customerId: number
  customerName: string
  receivableId: number
  amount: number
  method: string
  receivedAt: string
  remark: string
  createdAt: string
}

export interface Payment {
  id: number
  tenantId: number
  supplierId: number
  supplierName: string
  payableId: number
  amount: number
  method: string
  paidAt: string
  remark: string
  createdAt: string
}

export interface FinanceSummary {
  totalReceivable: number
  totalReceived: number
  overdueReceivable: number
  totalPayable: number
  totalPaid: number
}

// 财务单据状态：text 为 i18n key，color 为 antd Tag 颜色
export const FINANCE_STATUS: Record<string, { text: string; color: string }> = {
  pending: { text: 'finance.statusPending', color: 'default' },
  partial: { text: 'finance.statusPartial', color: 'orange' },
  paid: { text: 'finance.statusPaid', color: 'green' },
  overdue: { text: 'finance.statusOverdue', color: 'red' },
}

// 收付款方式：text 为 i18n key，color 为 antd Tag 颜色
export const PAY_METHOD: Record<string, { text: string; color: string }> = {
  cash: { text: 'finance.methodCash', color: 'green' },
  bank: { text: 'finance.methodBank', color: 'blue' },
  alipay: { text: 'finance.methodAlipay', color: 'cyan' },
  wechat: { text: 'finance.methodWechat', color: 'green' },
  other: { text: 'finance.methodOther', color: 'default' },
}

// ---------- 库存盘点 ----------

export interface Stocktake {
  id: number
  tenantId: number
  code: string
  warehouseId: number
  warehouseName: string
  status: string
  totalItems: number
  countedItems: number
  profitQty: number
  lossQty: number
  remark: string
  operatorId: number
  operatorName: string
  completedAt: string | null
  createdAt: string
  updatedAt: string
}

export interface StocktakeItem {
  id: number
  tenantId: number
  stocktakeId: number
  productId: number
  productName: string
  skuCode: string
  unit: string
  bookQty: number
  physicalQty: number
  diffQty: number
  counted: boolean
  remark: string
  createdAt: string
  updatedAt: string
}

export interface StocktakeDetail extends Stocktake {
  items: StocktakeItem[]
}

export interface CreateStocktakeRequest {
  warehouseId: number
  productIds?: number[]
  remark?: string
}

export interface AddStocktakeItemRequest {
  productId: number
  remark?: string
}

export interface RecordStocktakeItemRequest {
  physicalQty: number
  remark?: string
}

export interface BatchRecordStocktakeRequest {
  items: { itemId: number; physicalQty: number; remark?: string }[]
}

export interface StocktakeSummary {
  draftCount: number
  countingCount: number
  completedCount: number
  cancelledCount: number
  totalProfitQty: number
  totalLossQty: number
}

// 盘点单状态：text 为 i18n key，color 为 antd Tag 颜色
export const STOCKTAKE_STATUS: Record<string, { text: string; color: string }> = {
  draft: { text: 'stocktake.statusDraft', color: 'default' },
  counting: { text: 'stocktake.statusCounting', color: 'processing' },
  completed: { text: 'stocktake.statusCompleted', color: 'green' },
  cancelled: { text: 'stocktake.statusCancelled', color: 'red' },
}
