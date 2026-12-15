# 架构

写在前面：这套分层的目标不是「显得规范」，而是让三个问题各有唯一答案——**这个接口走哪条路**、**这个查询带没带租户**、**这个业务规则写在哪**。

---

## 一次请求的完整路径

```
HTTP Request
   ↓
middleware          CORS → Logger → Recovery → Auth（校验 Bearer，注入当前用户）
   ↓                → RequireRole（角色不够直接 403）
router              internal/router/router.go 按角色挂载
   ↓
handler             参数绑定与校验 → 调 service → 包成 {code, message, data}
   ↓
service             业务编排、跨表写入、状态流转
   ↓
repository          拼查询条件（含 tenant_id）、软删除过滤、落库
   ↓
model               GORM 实体 + 请求/响应结构
```

反向回来只有一条纪律：**handler 不碰 `*gorm.DB`**。handler 里一旦出现 `db.Where(...)`，租户过滤和软删除就随时可能漏。

---

## 四层各管什么

| 层 | 管 | 明确不管 |
|---|---|---|
| `handler` | HTTP 语义：绑定、校验、状态码、统一响应 | 业务判断、SQL |
| `service` | 业务规则、跨表写入、状态机 | HTTP 细节、SQL 拼装 |
| `repository` | 查询条件、租户过滤、软删除、落库 | 业务判断（不写「库存不够就报错」这种） |
| `model` | 表结构与传输结构 | 任何行为 |

**为什么 repository 是 interface：** 换实现不用动 service，测 service 时可以直接塞假仓储。目前只有一个 `*DB` 实现，interface 的收益主要在测试和「强迫你先把契约想清楚」。

---

## 多租户

这台机器上所有的漏租户都来自同一个动作：**手写 SQL 时忘了加 `where tenant_id = ?`**。靠 review 挡不住，所以分三层：

| 层 | 做法 |
|---|---|
| 数据 | 每张业务表都有 `TenantID int64`，唯一键优先包含 `(tenant_id, ...)`，例如库存是 `(tenant_id, warehouse_id, sku_id)` |
| 仓储 | `Get / List / Update / Delete` 全部从上下文取当前租户，拼进条件。上层拿不到「不带租户」的入口 |
| NLQ | 模型生成的 SQL 用 `__TID__` 哨兵占位，服务端替换；替换后再扫一遍有没有硬编码的其他租户 |

软删除统一用 GORM 的 `gorm.DeletedAt`，仓储层不额外写 `deleted_at is null`。

第三层值得单独说一句：**永远不要让模型自己填 tenant_id**。它一定会编。哨兵占位 + 服务端替换 + 事后扫描，是唯一能同时保住灵活性和隔离的做法。

---

## 依赖注入

所有接线只在 `internal/router/router.go` 的 `NewRouter` 里：

```go
userRepo := repository.NewUserRepository(db)
userSvc  := service.NewUserService(userRepo, tenantRepo)
userHdl  := handler.NewUserHandler(userSvc)

api := r.Group("/api/v1")
api.Use(middleware.AuthMiddleware(jwtSecret))
api.GET("/users", middleware.RequireRole("admin"), userHdl.List)
```

没有全局单例，没有 `init()` 里偷偷注册。代价是 `NewRouter` 很长；收益是**「这个接口到底经过哪些东西」永远只有一个地方能回答**。

`RequireRole(...)` 必须挂在 `AuthMiddleware` 之后——它依赖后者注入的用户。顺序错了不报错，只是永远 403。

---

## 前端

```
src/
├── api/          按模块分文件，统一走 request.ts（注入 Bearer、401 时自动刷新重试、统一错误）
├── auth/         token.ts —— localStorage 读写
├── components/   跨页面组件
├── hooks/
├── i18n/         index.tsx（Provider + useTranslation/t）+ locales/zh-CN.ts + en-US.ts
├── layouts/      MainLayout.tsx + MainLayout.less（侧边菜单 + 语言切换）
├── pages/        每页一个文件夹：Xxx.tsx + Xxx.less
├── store/        AuthContext.tsx（user / loading / login / register / logout / refreshUser）
├── types/        共享类型
├── utils/
├── App.tsx       路由表 + RequireAuth 守卫
└── index.css     只有 reset 和两三个工具类
```

**令牌续期**在 `request.ts` 的响应拦截器里：401 → 拿 refreshToken 换新的 → 重放原请求。并发请求触发多次刷新时靠一个 pending 队列合并。

### i18n：把漏翻变成编译错误

```ts
// locales/zh-CN.ts —— 唯一真源
export const zhCN = { common: { save: '保存' } } as const
export type Dict = typeof zhCN

// locales/en-US.ts —— 少一个 key，tsc 直接报错
const enUS: Dict = { common: { save: 'Save' } }
```

`npm run build` 里带 `tsc -b`，所以漏翻进不了主干。运行时兜底链是**当前语言 → 中文 → key 本身**，绝不空白。

已知缺口：`t('some.key')` 是运行时按点路径解析的，`tsc` 管不到 key 拼错。想补可以给 `t` 加泛型约束到 key 的联合类型上，成本不高，暂时没做。

### 样式：按页面分文件

每个页面独占文件夹，根节点挂唯一作用域类：

```
pages/Order/Order.tsx     ← <div className="order-page">
pages/Order/Order.less    ← .order-page { .page-header {} .modal-form {} }
```

结构样式全写在页面自己的 `.less` 里，不往全局 css 塞、也不用 utility class 拼。好处是改一个页面不可能碰到另一个页面；代价是会有少量重复——这个交换是值的。

`less` 是 devDependency，Vite 原生编译，不需要额外配置。

---

## 测试

9 个包，覆盖的是「错了会静默烂掉」的地方：

```
internal/nlq/freesql_test.go             SQL 校验器：注入、白名单、多语句
internal/nlq/llm_test.go                 provider 切换与超时
internal/nlq/generic_test.go             通用对话兜底
internal/nlq/tavily_test.go              联网检索
internal/service/inventory_purchase_test.go   采购确认入库的库存与流水
internal/service/stocktake_test.go       盘点差异过账
internal/service/product_service_test.go
internal/service/finance_service_test.go
internal/config/yamlcheck_test.go        配置加载与默认值
```

handler 层没有单测——它基本是转发，测它的收益不如测 service。前端没有测试。

```bash
make test        # go test ./...
```
