# ERP 全栈项目（Go + React）

一个基于 **Go (Gin) + React (Vite + TypeScript + Ant Design)** 的进销存 / ERP 全栈应用脚手架，具备清晰的分层架构、基于 JWT 的多租户鉴权、按角色的权限控制、以及 key 化的中英文国际化能力。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端框架 | Gin v1.12 |
| ORM | GORM（默认 MySQL，支持 PostgreSQL；`database.driver` 为 `none`/`memory` 时仅返回空 DB，当前未提供内存仓储实现） |
| 鉴权 | JWT（AccessToken + RefreshToken）+ 基于角色的中间件 |
| 前端框架 | React 18 + TypeScript |
| UI 组件库 | Ant Design 5 |
| 构建工具 | Vite 6 |
| 路由 | React Router 6 |
| HTTP 客户端 | Axios |
| 国际化 | 自研 key 化 i18n（中 / 英双词典 + 运行时回退） |
| 样式 | Less（按页面分文件，作用域隔离） |

## 功能模块

项目已内置一套较为完整的进销存业务模块：

| 模块 | 说明 | 默认权限 |
|------|------|----------|
| 认证 / 账户 | 注册（一步建租户 + 管理员）、登录、刷新令牌、登出、个人信息、改密码 | 任意登录用户 |
| 仪表盘 | 经营概览统计（库存、订单、金额等） | 任意登录用户 |
| 用户管理 | 租户内用户的增删改查 | 管理员 |
| 仓库 | 仓库信息的增删改查 | 管理员 / 经理 |
| 商品目录 | 商品分类的增删改查 | 管理员 / 经理 |
| 商品 | 商品（含分类、多仓库库存）增删改查 | 管理员 / 经理 |
| 库存 | 入库 / 出库 / 调整等库存变动、库存列表、库存流水 | 管理员 / 经理 |
| 订单 | 销售订单创建、列表、详情、状态流转、删除（员工可下单） | 管理员 / 经理 / 员工 |
| 客户 | 客户信息增删改查 | 管理员 / 经理 |
| 供应商 | 供应商信息增删改查 | 管理员 / 经理 |
| 采购单 | 采购单创建、列表、详情、确认入库（增库存 + 写流水）、状态流转、删除 | 管理员 / 经理 |

角色：`admin`（租户管理员，可管理本租户所有资源与用户） / `manager`（经理，可管理业务数据） / `staff`（员工，受限操作）。

## 项目结构

```
.
├── cmd/
│   └── server/
│       └── main.go                  # 程序入口
├── internal/                         # 后端内部代码（不可外部引用）
│   ├── config/                      # 配置加载
│   ├── context/                     # gin.Context 扩展（写入/读取当前用户）
│   ├── db/                          # 数据库连接与 AutoMigrate
│   ├── handler/                     # HTTP 处理器（参数校验、调用 Service、返回响应）
│   ├── service/                     # 业务逻辑层
│   ├── repository/                  # 数据访问层（GORM 实现）
│   ├── model/                       # 数据模型 & 请求/响应结构
│   ├── middleware/                  # 中间件（CORS、Recovery、Logger、Auth、RequireRole）
│   └── router/                      # 路由注册与依赖注入
├── pkg/                             # 可复用工具包
│   ├── response/                    # 统一响应格式
│   └── logger/                      # 日志工具
├── configs/
│   └── config.yaml                  # 配置文件
├── web/                             # React 前端
│   ├── src/
│   │   ├── api/                     # API 请求封装（按模块分文件）
│   │   ├── auth/                    # 令牌本地存取（token.ts）
│   │   ├── components/              # 通用组件
│   │   ├── hooks/                   # 自定义 Hooks
│   │   ├── i18n/                    # 国际化（见「国际化」章节）
│   │   │   ├── index.tsx            # Provider + useTranslation / useI18n
│   │   │   └── locales/
│   │   │       ├── zh-CN.ts         # 中文词典（真源，导出 Dict 类型）
│   │   │       └── en-US.ts         # 英文词典（与 zh-CN 同结构）
│   │   ├── layouts/                 # 布局组件（MainLayout + MainLayout.less）
│   │   ├── pages/                   # 页面组件（每个页面一个文件夹，见「样式约定」）
│   │   │   ├── Login/   Login.tsx + Login.less
│   │   │   ├── Dashboard/ ...
│   │   │   ├── UserManagement/ ...
│   │   │   ├── Profile/ Customer/ Supplier/ Warehouse/ Category/
│   │   │   └── Product/ Inventory/ Order/ Purchase/ （各 Xxx.tsx + Xxx.less）
│   │   ├── store/                   # 全局状态（AuthContext.tsx）
│   │   ├── types/                   # TypeScript 类型定义
│   │   ├── utils/                   # 工具函数
│   │   ├── App.tsx                  # 根组件 & 路由
│   │   ├── main.tsx                 # 入口
│   │   └── index.css                # 全局样式（仅 reset + 少量工具类）
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts               # Vite 配置（开发代理 /api → :8080）
│   └── tsconfig.json
├── go.mod
├── go.sum
└── Makefile
```

## 快速开始

### 环境要求

- Go >= 1.26（以 go.mod 中的 `go` 指令为准）
- Node.js >= 18
- npm >= 9

### 1. 安装依赖

```bash
# 后端
go mod tidy

# 前端
cd web && npm install
```

### 2. 开发模式（前后端分别启动）

```bash
# 终端 1：启动后端（监听 :8080）
go run cmd/server/main.go -config configs/config.yaml

# 终端 2：启动前端（监听 :5173，自动代理 /api 到后端 :8080）
cd web && npm run dev
```

浏览器访问 http://localhost:5173

> 提示：第一次启动若配置了真实数据库，会自动建库并 AutoMigrate 建表；无需手动建表。若 `database.driver` 设为 `none`/`memory` 或留空，服务虽能启动但数据层返回空 DB，所有依赖数据库的功能将不可用，仅适合不依赖数据的纯逻辑调试，不建议用于实际运行。

### 3. 生产构建

前端是独立的静态 SPA，后端仅提供 API（**当前未将前端嵌入 Go 二进制**，也没有静态文件服务），因此两者分开部署：

```bash
# 1) 构建前端静态资源
cd web && npm run build        # 产物位于 web/dist/（HTML + JS + CSS）

# 2) 构建后端 API 服务
go build -o dist/server cmd/server/main.go

# 3) 运行后端（默认 :8080）
./dist/server -config configs/config.yaml
```

**前端部署**：将 `web/dist/` 交给任意静态服务器 / Nginx 托管，并让 `/api` 反向代理到后端 `:8080`。示例 Nginx 片段：

```nginx
server {
    listen 80;
    root /path/to/web/dist;
    try_files $uri $uri/ /index.html;   # SPA 回退

    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
    }
}
```

### Makefile 速查

```bash
make dev         # 同时启动前后端开发服务
make build       # 构建前端 + 后端
make run         # 运行已构建的后端服务
make tidy        # 安装后端依赖
make install-web # 安装前端依赖
make clean       # 清理 dist / node_modules
```

## 架构说明

### 后端分层架构

请求流向：`HTTP Request → Middleware → Router → Handler → Service → Repository → Response`

```
Handler     负责接收 HTTP 请求、参数校验、调用 Service、返回统一响应
Service     负责业务逻辑编排
Repository  负责数据持久化（默认 GORM + MySQL，支持 PostgreSQL；`driver` 为 `none`/`memory` 时返回空 DB，当前无内存仓储实现）
```

依赖注入在 `internal/router/router.go` 的 `NewRouter` 中完成，新增模块只需：
1. 在 `model/` 定义模型
2. 在 `repository/` 实现数据访问
3. 在 `service/` 实现业务逻辑
4. 在 `handler/` 实现 HTTP 处理
5. 在 `router/registerRoutes` 中注入依赖并注册路由

### 前端结构

```
api/          按模块组织 API 调用，统一通过 request.ts 处理拦截（注入令牌、统一错误）
pages/        页面级组件，每个页面一个文件夹（见「样式约定」）
layouts/      布局组件（侧边菜单 + 顶栏语言切换）
store/        全局状态（AuthContext 提供 user / login / logout）
auth/         令牌在浏览器本地的存取工具（localStorage）
i18n/         国际化（见「国际化」章节）
types/        全局类型定义
```

## 鉴权与权限

- 登录成功后，后端返回 `accessToken` + `refreshToken`；前端通过 `auth/token.ts` 存入 `localStorage`，并在 `request.ts` 中以 `Authorization: Bearer <accessToken>` 发送。
- 访问令牌过期时，前端自动用刷新令牌调用 `/api/v1/auth/refresh` 续期。
- 全局状态由 `store/AuthContext.tsx` 提供：`useAuth()` 可拿到 `user / loading / login / register / logout / refreshUser`。
- 受保护的路由由 `RequireAuth` 组件守卫；后端则通过 `middleware.AuthMiddleware`（校验 Bearer Token 并注入当前用户）与 `middleware.RequireRole(...)`（角色校验，必须放在 AuthMiddleware 之后）双重保护。

## 国际化（i18n）

采用 **key 化** 方案：中英文分别放在两个文件中，使用**完全相同**的 key（点路径，如 `common.save`、`order.confirmAction`），而非把中文当作 key。

- `web/src/i18n/locales/zh-CN.ts` —— 中文词典，**唯一真源**；导出 `export type Dict = typeof zhCN`。
- `web/src/i18n/locales/en-US.ts` —— 英文词典，声明为 `const enUS: Dict = {...}`。因为英文词典被强制约束为 `Dict` 类型，**只要漏翻任何一个 key，`tsc` 就会直接报编译错误**，TypeScript 自动保证双语 parity。
- `web/src/i18n/index.tsx` —— 提供 `I18nProvider`、`useTranslation` / `useI18n`（兼容 react-i18next 用法），以及 `t(key, params)`：
  - 按点路径解析嵌套字典；
  - 兜底链：**当前语言 → 中文 → key 本身**（缺失也绝不出现空白或乱码）；
  - 语言选择持久化到 `localStorage`（键 `erp-locale`），同时切换 antd 组件的本地化（`zh_CN` / `en_US`）。

**使用方式：**

```tsx
import { useTranslation } from '@/i18n'

function MyPage() {
  const { t, locale, setLocale } = useTranslation()
  return (
    <>
      <h1>{t('dashboard.title')}</h1>
      <Button onClick={() => setLocale('en-US')}>{t('common.switchLang')}</Button>
      {/* 带参数的插值：定义文案 "共 {count} 条" */}
      <span>{t('common.totalCount', { count: 12 })}</span>
    </>
  )
}
```

**新增 / 修改文案的步骤：**

1. 在 `zh-CN.ts` 的对应分组下添加 / 修改 key（受 `Dict` 类型约束，结构即规范）；
2. 在 `en-US.ts` 的**相同路径**补上对应英文；
3. 页面中用 `t('your.new.key')` 引用。

## 样式约定（Less，按页面分文件）

- 每个页面**独占一个文件夹**，内部同时包含代码文件与样式文件：

  ```
  src/pages/Order/
    Order.tsx     # 页面代码
    Order.less    # 页面样式
  ```

- 页面根节点使用**唯一的作用域类**（如 `.order-page`、`.dashboard-page`、`.customer-page`），所有结构样式（`.page-header`、`.modal-form`、`.form-row` 等）都写在该页 `.less` 内，避免跨页面样式互相污染。
- 只有真正跨页面通用的工具类保留在全局 `src/index.css` 中（目前仅 `.full-width`、`.text-muted`）。
- `less` 已作为 devDependency 安装，Vite 原生编译 `.less`，无需额外配置。布局组件样式同理放在 `layouts/MainLayout.less`。

## API 参考

统一前缀 `/api/v1`。认证接口公开，其余均需在请求头携带 `Authorization: Bearer <accessToken>`。

### 认证（公开）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/register` | 一步注册租户 + 管理员账户 |
| POST | `/api/v1/auth/login` | 登录，返回双令牌 |
| POST | `/api/v1/auth/refresh` | 用刷新令牌换取新的访问令牌 |

### 账户维护（任意登录用户）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/logout` | 登出 |
| GET | `/api/v1/auth/me` | 获取当前用户 |
| PUT | `/api/v1/auth/profile` | 修改个人信息 |
| PUT | `/api/v1/auth/password` | 修改密码 |
| GET | `/api/v1/dashboard` | 仪表盘统计 |

### 业务接口（受角色限制）

| 模块 | 路径 | 方法 | 权限 |
|------|------|------|------|
| 用户管理 | `/api/v1/users` | GET / POST | 管理员 |
| 用户管理 | `/api/v1/users/:id` | GET / PUT / DELETE | 管理员 |
| 仓库 | `/api/v1/warehouses` | GET / POST | 管理员 / 经理 |
| 仓库 | `/api/v1/warehouses/:id` | GET / PUT / DELETE | 管理员 / 经理 |
| 商品分类 | `/api/v1/categories` | GET / POST | 管理员 / 经理 |
| 商品分类 | `/api/v1/categories/:id` | GET / PUT / DELETE | 管理员 / 经理 |
| 库存 | `/api/v1/inventories/stock-in` | POST | 管理员 / 经理 |
| 库存 | `/api/v1/inventories` | GET | 管理员 / 经理 |
| 库存 | `/api/v1/inventories/history` | GET | 管理员 / 经理 |
| 商品 | `/api/v1/products` | GET / POST | 管理员 / 经理 |
| 商品 | `/api/v1/products/:id` | GET / PUT / DELETE | 管理员 / 经理 |
| 订单 | `/api/v1/orders` | GET / POST | 管理员 / 经理 / 员工 |
| 订单 | `/api/v1/orders/:id` | GET / DELETE | 管理员 / 经理 / 员工 |
| 订单 | `/api/v1/orders/:id/status` | PUT | 管理员 / 经理 / 员工 |
| 客户 | `/api/v1/customers` | GET / POST | 管理员 / 经理 |
| 客户 | `/api/v1/customers/:id` | GET / PUT / DELETE | 管理员 / 经理 |
| 供应商 | `/api/v1/suppliers` | GET / POST | 管理员 / 经理 |
| 供应商 | `/api/v1/suppliers/:id` | GET / PUT / DELETE | 管理员 / 经理 |
| 采购单 | `/api/v1/purchase-orders` | GET / POST | 管理员 / 经理 |
| 采购单 | `/api/v1/purchase-orders/:id` | GET / DELETE | 管理员 / 经理 |
| 采购单 | `/api/v1/purchase-orders/:id/confirm` | POST（确认入库） | 管理员 / 经理 |
| 采购单 | `/api/v1/purchase-orders/:id/status` | PUT | 管理员 / 经理 |

### 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

## 智能问数（自然语言 → 只读查询 → 分析）

本项目内置「智能问数（NLQ）」能力：用中文提问，后端调用大模型（**本地 Ollama 或云端 DeepSeek / 通义千问等，可配置切换**），按 `nlq.useTemplates` / `nlq.allowFreeSQL` 决定走「查询模板路由」还是「自由生成只读 SQL」（服务端自动注入当前租户 `tenant_id`），执行后把结果交模型汇总为自然语言回答；模板与自由 SQL 均无法回答时，自动转通用对话兜底（可联网检索最新 / 外部信息）。适合老板/业务人员直接问数——用本地模型可做到数据不出本机、零 token 成本，用云端模型则可显著提升复杂 SQL 的生成准确率。

### 架构与安全闸门

```
提问 → 模型选模板 ──命中──▶ 只读执行（tenant_id 由服务端注入）→ 模型汇总回答
                  └─未命中──▶ 阶段2：把表模型交给模型生成 SQL → 严格校验 → 只读执行 → 模型汇总
```

- **租户隔离**：模板 SQL 自带 `tenant_id = ?`；自由 SQL 中模型用哨兵 `__TID__` 占位，由服务端**替换为当前租户整数 ID** 后再执行，模型既拿不到也改不了 tenant 的值。校验还会扫描注入后的 SQL，拒绝任何硬编码的非当前租户条件。
- **只读**：模板均为 `SELECT`；自由 SQL 经 `IsReadOnlySQL` 校验（禁写/改/DDL、禁多语句、禁 `?` 占位符），并强制走一张**只读数据库账号**（建议另建）进一步加固。
- **表/列白名单**：自由 SQL 只允许查询业务分析表（products/customers/suppliers/warehouses/categories/inventories/inventory_histories/orders/order_items/order_histories/purchase_orders/purchase_order_items/product_warehouses）以及 `users` 表（用户/员工）。`users` 属身份数据但模型层已带 `tenant_id`，故允许在**租户隔离前提下做有限查询**：仅可取非敏感列（id/name/username/email/phone/role/status），仍禁止 `SELECT *` 与 `password`/`token`/`secret` 等敏感列；`tenants` 表始终禁止。`users` 同样按租户哨兵 `__TID__` 隔离，查询必须至少关联一张带 `tenant_id` 的表。`order_histories`（订单修改历史/审计流水）亦按 `__TID__` 隔离，用于回答「某订单的修改记录 / 谁取消了订单」等审计类问数；其 `before`/`after`/`changes` 为 JSON 文本列，通常无需 SELECT。`order_histories` 的 JSON 成员提取**禁止使用 -> / ->> 运算符（MySQL 5.7 不支持，会报 1064）**，须改用 `JSON_UNQUOTE(JSON_EXTRACT(NULLIF(col,''),'$.path'))`——务必用 `NULLIF(col,'')` 包裹，否则空串 `""` 会触发 `Invalid JSON text ... The document is empty.`（错误 3141）；校验层已对 `-->` 运算符做预拒绝并触发自我修正。数据层 `recordHistory` 已将空的 JSON 快照规整为合法空对象 `"{}"`，从根源避免新数据出现空串。
- **结果保护**：自由 SQL 用派生表包裹并 `LIMIT ?` 封顶到 `nlq.maxRows`（默认 200）行。

### 前端 AI 助手（聊天体验）

- **Markdown 渲染**：AI 回复以 Markdown 展示（支持标题/列表/表格/代码块/引用等，GFM），且默认不渲染原始 HTML，避免 XSS。
- **聊天记录持久化**：对话按租户（`ai_chat_history_<tenantId>`）保存在浏览器 localStorage，打开 AI 助手时自动加载**最近 20 条**；可一键「清空聊天记录」。
- **多轮上下文**：每次提问都会把当前对话历史（最多最近 20 轮）作为上下文一并送入模型，因此即使是刷新后从持久化记录里恢复的旧对话，模型也能理解代词指代、延续前文（如「上面那个商品的库存是多少」）。后端 `Ask` 接收 `history` 字段并透传到模板选择/SQL 生成/汇总/通用对话各环节。

### 大模型选择：本地 or 云端

大模型客户端由 `configs/config.yaml` 的 **`llm` 段**统一配置，支持本地与云端两类 provider，业务代码只依赖 `nlq.LLM` 接口（`internal/nlq/llm.go`），切换模型无需改代码：

| provider | 适用 | baseURL | model 示例 | apiKey |
| --- | --- | --- | --- | --- |
| `ollama` | 本地部署，数据不出本机、零 token 成本 | `http://localhost:11434`（默认） | `qwen2.5-coder:14b`、`qwen2.5:14b` | 不需要 |
| `openai` | 云端及一切 OpenAI 兼容服务 | DeepSeek：`https://api.deepseek.com/v1` | `deepseek-v4-flash`（性价比高，推荐）/ `deepseek-v4-pro` | 必填 |
| `openai` | 同上 | 通义千问：`https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-plus` / `qwen-max` | 必填 |
| `openai` | 本机 Ollama 的 OpenAI 兼容模式 | `http://localhost:11434/v1` | 任意已拉取模型 | 可留空 |

> 选型建议：自由 SQL 生成对模型能力较敏感，本地 14B 级模型（尤其非代码专用模型）容易出现列名/别名幻觉。追求准确率优先用云端 **DeepSeek V4-Flash**（价格约 $0.14/$0.28 每百万 token，轻度使用月成本个位数元）；坚持本地则建议换成代码专用的 `qwen2.5-coder:14b`。

**方案 A：本地 Ollama**

```bash
ollama serve
ollama pull qwen2.5-coder:14b
```

```yaml
llm:
  provider: "ollama"
  model: "qwen2.5-coder:14b"
  baseURL: "http://localhost:11434"
  timeoutSec: 120
  enabled: true
```

**方案 B：云端 DeepSeek / 通义千问**

```yaml
llm:
  provider: "openai"
  model: "deepseek-v4-flash"                # 通义千问改 qwen-plus
  baseURL: "https://api.deepseek.com/v1"    # 通义千问改 https://dashscope.aliyuncs.com/compatible-mode/v1
  apiKey: "sk-xxxx"                          # 建议用环境变量 LLM_API_KEY 注入，勿提交进仓库
  timeoutSec: 120
  enabled: true
```

**方案 C：云端为主 + 本地兜底（推荐生产）**

配置 `fallback` 后，主模型出现网络不可达 / 超时等**基础设施故障**时自动降级到兜底模型（模型正常返回但内容有误不会触发降级，那属于逻辑层，由 `correctSQL` 重试处理）：

```yaml
llm:
  provider: "openai"
  model: "deepseek-v4-flash"
  baseURL: "https://api.deepseek.com/v1"
  apiKey: "sk-xxxx"
  timeoutSec: 120
  enabled: true
  fallback:
    provider: "ollama"
    model: "qwen2.5:14b"
    baseURL: "http://localhost:11434"
    timeoutSec: 120
```

环境变量可覆盖主配置（不含 fallback）：`LLM_PROVIDER` / `LLM_MODEL` / `LLM_BASE_URL` / `LLM_API_KEY` / `LLM_ENABLED`。

> **向后兼容**：`llm.provider` 留空时会自动回退到旧的 `ollama` 段，历史配置无需改动即可继续运行；一旦填写了 `llm.provider`，则以 `llm` 段为准、忽略 `ollama` 段。

### 启用步骤

1. 按上一节选定并配置好 `llm` 段（本地需先 `ollama serve` 并拉取模型）。

2. 在 `configs/config.yaml` 开启 NLQ：

   ```yaml
   nlq:
     enabled: true
     maxRows: 200
     allowFreeSQL: true   # 模板未命中时允许模型自由生成 SQL（阶段2）；false 则仅用模板
     useTemplates: false  # 是否启用查询模板路由；false 则跳过模板，直接走自由 SQL（当前默认）
   ```

   （环境变量 `LLM_*` / `OLLAMA_*` / `NLQ_ALLOW_FREE_SQL` / `NLQ_USE_TEMPLATES` 可覆盖；`NLQ_ALLOW_FREE_SQL=false` 关闭自由 SQL 兜底，`NLQ_USE_TEMPLATES=false` 跳过模板直接自由 SQL）

3. 重启服务后调用：

   ```bash
   curl -X POST http://localhost:8080/api/v1/nlq \
     -H "Authorization: Bearer <token>" \
     -H "Content-Type: application/json" \
     -d '{"question":"本月销售额是多少？库存有哪些预警？"}'
   ```

   返回结构含 `question` / `templateId` / `sql` / `columns` / `rows` / `answer` / `note`：走模板或自由 SQL 时 `templateId`/`sql`/`columns`/`rows` 有值；转通用对话或联网兜底时这些字段为空，仅 `answer` 与 `note`（如 `note="generic"`）有值。端点 `POST /api/v1/nlq`，需登录（任意角色），仅只读。

### 前端入口：AI 助手菜单

前端侧边栏已内置 **AI 助手** 菜单项（`/ai`），进入即是一个对话式问数界面：

- 顶部提示与示例问题（本月销售额、库存预警、销量 Top10、各仓库存、最近订单）可一键发送；
- 回答以气泡展示，并可折叠查看「查询到的数据」（表格）与「执行的 SQL」；
- 直接回车发送、Shift+Enter 换行；
- 若后端未开启 `nlq.enabled`，界面会在回复中给出明确的开启引导而非报错。

### 可调用的模板（模型自动选择）

`sales_this_month` / `purchase_this_month` / `sales_trend` / `low_stock` / `inventory_by_warehouse` / `top_products` / `order_status_summary` / `recent_orders` / `stock_in_out_trend` / `overview`。

### 扩展路线

- **阶段 1（模板，可选）**：`nlq.useTemplates=true` 时，模型先选模板 + 填参，SQL 由我们控制，最安全；当前默认 `useTemplates=false`，跳过模板直接走自由 SQL。
- **阶段 2（自由 SQL，模板未命中时自动启用）**：把表模型交给模型生成 `SELECT`，经 `internal/nlq/freesql.go` 的 `ValidateFreeSQL` 严格校验（只读 / 表列白名单 / 强制租户注入 / 行数封顶）后执行；由 `nlq.allowFreeSQL` 开关控制，可随时关闭回到纯模板模式。
- **自由 SQL 的提示词约束（规避多语句 / 幻觉表）**：本系统使用 **MySQL 5.7**，`sqlSystemPrompt` 明确规定——① 只输出**一条普通 SELECT**，禁止 CTE（`WITH`，5.7 不支持）/ 派生表（`FROM (SELECT ...) x`）/ 多语句；② 只能查真实存在的表，**没有 `sales` 表**，销售数据一律用 `orders JOIN order_items JOIN products` 统计；③ 附「Top10 销量」等 few-shot。校验侧另加 `multiStmtRe` 拦截「`) SELECT`/`)` WITH`」这类残缺多语句/CTE 写法（合法子查询不会误判）。
- **自我修正与自检（避「多加分条件 / 查不到数据」）**：自由 SQL 的 `askFreeSQL` 是一个有上限（最多 4 次）的修正循环，依次经过：① 安全校验 `ValidateFreeSQL`（失败则把错误反馈修正）；② **合理性自检** `selfCheckSQL`——当 SQL 含日期/时间过滤（`dateFilterRe`）时，让模型复核是否多加了用户未要求的条件（如未经询问的日期范围/状态），有则去掉重试；③ 执行；④ **无数据自检** `emptySelfCheck`——若执行返回 0 行，让模型判断是否因条件过严（多余日期窗口/状态限制）导致，是则放宽重试，否则如实返回「暂无相关数据」。任意环节失败均可触发一次修正，仍失败才转通用对话兜底。提示词 `sqlSystemPrompt` 也新增第 6 条硬规则：不要添加用户未要求的过滤条件（没指定时间就别加日期条件，没限制状态就别加 status）。
- **通用对话兜底**：当问题无法生成安全 SQL 时（模板与自由 SQL 均关闭、或自由 SQL 被安全规则拒绝 / 执行失败 / 模型判为超出范围），自动转交 AI 通用对话，直接返回模型基于自身知识的回答，而非报错提示。
- **通用对话联网搜索（可选）**：大模型本身无网络能力。在 `nlq` 配置中同时设置 `tavilyApiKey`（Tavily API Key）与 `webSearch: true` 后，通用对话兜底会通过 `web_search` 工具（function calling）走「工具轮 → 总结轮」两阶段：① **工具轮（最多 2 轮，传 tools）**：模型判断需要最新/外部信息（天气、汇率、新闻、官方文档等）时调用 `web_search`，由 `tavily.go` 检索并回填；即便模型首轮未主动调用工具（例如从历史对话里复述了旧答案），也会以用户问题为 query **强制兜底检索一次**，避免用过期的本地/历史数据作答。② **总结轮（必走一轮，不传 tools、以 `num_predict` 限长、temperature=0）**：基于检索资料直接给出「结论 + 含具体数值的依据」的短答，不罗列来源链接、不生成表格。`LLM` 接口的 `ChatWithTools`（`internal/nlq/ollama.go` 与 `openai.go` 各自实现）支持 `tool_calls` 与输出限长，`tavily.go` 实现 Tavily 客户端与工具定义，`service.go` 的 `chatGenericWithSearch` 编排该循环；未配置或检索异常时自动降级为纯本地知识的普通对话。环境变量 `TAVILY_API_KEY` / `NLQ_WEB_SEARCH` 可覆盖。
- **关于 `-- CANNOT`**：当问题明确涉及被禁止的表（如「一共有多少**租户**」「有哪些**用户**」）或无法用单条 `SELECT` 表达时，模型会输出 `-- CANNOT`，系统返回友好提示**而非报错**。这是刻意的安全边界——`users`/`tenants` 等身份/管理表一律不可经 NLQ 查询，避免跨租户泄漏。普通业务问题（销售/库存/采购/商品/客户/供应商/仓库）应正常生成 SQL，若频繁误判为 CANNOT，可调优 `sqlSystemPrompt` 的 few-shot 示例。
- 新增模板：在 `internal/nlq/templates.go` 的 `templates` 中追加，**SQL 必须带 `tenant_id = ?`**。
- **运行日志（追踪用）**：所有 AI 调用统一经 `pkg/logger` 打印结构化日志，便于排查。① **每次请求大模型都会打印入参与出参**——`Chat` / `ChatWithTools`（Ollama 与 OpenAI 兼容实现均有）在调用前打印 `[AI:<环节>] 请求大模型 model/temp/history条数/user/system`（user/system 过长会被截断），调用后打印 `[AI:<环节>] 大模型返回 耗时/content`（失败则打印错误与状态码）；其第一个 `tag` 参数标明环节：`genSQL`（生成SQL）/ `correctSQL`（修正SQL）/ `chooseTemplate`（模板路由）/ `summarize`（汇总）/ `selfCheck`（合理性自检）/ `emptyCheck`（无数据自检）/ `generic`（通用对话）/ `genericSearch`（联网工具轮）/ `genericAnswer`（联网总结轮）。联网兜底路径经 `ChatWithTools` 调用，同样使用该 `[AI:<tag>]` 前缀。② 关键流程节点（handler 入口/出口、路由决策、模板命中、自由SQL 每次尝试与校验/执行结果、合理性自检与无数据自检结论、转通用对话兜底等）均在 `internal/nlq/*` 中打了 `Info/Warn/Error` 日志。

## 配置说明

配置文件位于 `configs/config.yaml`，支持：

- `server.port` / `server.mode` — 服务端口 / 运行模式（`debug` | `release` | `test`）
- `database.*` — 数据库配置（见下）
- `jwt.secret` / `jwt.accessExp` / `jwt.refreshExp` — JWT 密钥与令牌有效期（小时）
- `log.level` / `log.format` / `log.output` — 日志配置

可通过 `-config` 参数指定自定义配置文件路径：

```bash
./dist/server -config /path/to/config.yaml
```

> ⚠️ **安全提醒**：`config.yaml` 中的 `jwt.secret` 默认是占位值，生产环境**务必修改**，或通过环境变量 `JWT_SECRET` 注入；同时请修改默认数据库密码。

## 数据库配置（MySQL / PostgreSQL）

项目已集成 GORM，默认使用 MySQL，启动时自动建库（`CREATE DATABASE IF NOT EXISTS`）并自动迁移建表（AutoMigrate）。

`configs/config.yaml` 中的 `database` 段：

```yaml
database:
  driver: mysql            # mysql | postgres
  host: localhost
  port: 3306
  user: root
  password: "Chuang@123456"
  name: test_go
```

字段均可被同名环境变量覆盖（优先级更高）：

| 环境变量 | 对应字段 |
|----------|----------|
| `DB_HOST` | host |
| `DB_PORT` | port |
| `DB_USER` | user |
| `DB_PASSWORD` | password |
| `DB_NAME` | name |
| `JWT_SECRET` | jwt.secret |

- 若 `driver` 留空 / 设为 `none` / `memory`，则不使用数据库、返回空 DB；当前未实现内存仓储，所有数据库相关接口将不可用，仅用于不依赖数据的纯逻辑验证，不建议用于实际运行。
- 密码中若含 `@` 等特殊字符，配置里**原样填写即可**；DSN 由代码按 go-sql-driver 规则拼接（不要手动做 URL 转义，否则会认证失败）。

新增表：在 `internal/model/` 定义带 gorm 标签的结构体，并在 `internal/db/db.go` 的 `AutoMigrate` 中追加该模型即可，无需手写 SQL。

## 扩展指南

### 新增一个后端模块（以「订单」为例）

1. **Model** — `internal/model/order.go`：定义 `Order` 结构体和请求/响应类型
2. **Repository** — `internal/repository/order_repo.go`：实现 `OrderRepository` 接口
3. **Service** — `internal/service/order_service.go`：实现业务逻辑
4. **Handler** — `internal/handler/order_handler.go`：实现 HTTP 处理器
5. **Router** — 在 `internal/router/router.go` 的 `NewRouter` 注入依赖，并在 `registerRoutes` 中按角色注册路由

### 新增一个前端页面

1. 在 `web/src/pages/<Name>/` 创建 `<Name>.tsx` + `<Name>.less`（根节点使用唯一作用域类 `.xxx-page`）
2. 在 `web/src/api/` 添加对应的 API 调用（按模块分文件）
3. 在 `web/src/types/index.ts` 添加类型定义
4. 在 `web/src/App.tsx` 添加 `<Route>`
5. 在 `web/src/layouts/MainLayout.tsx` 的 `menuItems` 中添加菜单（文案使用 `t('menu.xxx')`）
6. 如涉及新增业务文案，按「国际化」章节在 `zh-CN.ts` / `en-US.ts` 中补充 key
