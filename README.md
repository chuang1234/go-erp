# go-erp

**一个把多租户后台的脏活先做完的起点。** Go (Gin) + React 18 + TypeScript + Ant Design。

[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![React](https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=black)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![MySQL](https://img.shields.io/badge/MySQL-5.7%20%7C%208.0-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

[本地启动](#本地启动) · [设计取舍](#四个值得看的设计取舍) · [智能问数](docs/nlq.md) · [架构](docs/architecture.md)

<details>
<summary><b>English</b></summary>

A multi-tenant ERP starter built with **Go (Gin) + React 18 + TypeScript + Ant Design**. Ships with JWT access/refresh tokens, three-tier role-based access, per-page Less scoping, key-based i18n with compile-time parity enforcement, and an NLQ module that turns Chinese questions into validated read-only SQL.

17 pages, 96 routes, 9 test packages. It is a **starting point, not a finished ERP** — no approval workflows, cost accounting, lot/serial tracking, or compliance audit. See [Known limitations](#已知限制) before using it in production.

```bash
cp configs/config.example.yaml configs/config.yaml
docker compose up -d && make tidy install-web && make dev
```

</details>

---

## 这是什么

一个可以直接拿来改的多租户 SaaS 后台：后端 96 条 API、前端 17 个业务页面、JWT 双令牌、`admin / manager / staff` 三级角色、中英文 i18n，外加一个把自然语言转成只读 SQL 的智能问数模块。

它**不是**成品 ERP。没有审批流、成本核算、批次/序列号追踪、多计量单位、财务凭证。它是一个**起点**——那些每个后台都要重写一遍的东西（租户隔离、权限、分页、表单、i18n、统一响应、错误处理），这里已经写完，而且写清楚了为什么这么做。

### 适合谁

| 适合 | 不适合 |
|---|---|
| 要开一个 SaaS 后台 / 进销存 / 轻 WMS，不想从零搭权限和多租户 | 想直接上线做生产的 ERP（缺审批流、核算、批次追踪、审计合规） |
| 想找一个分层清楚、能顺着读下去的 Go 全栈参考 | 想找一个开箱即用的低代码 / 无代码平台 |
| 想看看 Text-to-SQL 在真实业务库上怎么做安全边界 | 依赖 MySQL 8 的 CTE / 窗口函数（本项目以 5.7 为基准） |

---

## 本地启动

**环境要求**：Go >= 1.26（见 `go.mod`）、Node >= 18（npm >= 9）、MySQL 5.7 或 8.0。

### 1. 起数据库（二选一）

**A. Docker** —— 映射到 3307，不占你本机的 3306：

```bash
docker compose up -d
```

**B. 用你已有的 MySQL** —— 跳过这步，下一步把 `database.port` 改成你的端口（通常 3306）。

### 2. 准备配置

```bash
cp configs/config.example.yaml configs/config.yaml
```

> **已经有 `configs/config.yaml` 就跳过这行**，别覆盖——里面是你自己的密码和 API Key。

打开 `config.yaml`，把 `database` 段改成你的库。docker 起的就用默认的 `localhost:3307` / `root` / `erp_dev_pwd` / `go_erp`。`jwt.secret` 顺手换掉。

首次启动会自动 `CREATE DATABASE IF NOT EXISTS` 并 AutoMigrate 建表，不用手写 SQL。

### 3. 装依赖（只首次）

```bash
make tidy           # = go mod tidy
make install-web    # = cd web && npm install
```

### 4. 启动

开两个终端最省事，日志分开，停一个不影响另一个：

```bash
# 终端 1 —— 后端 :8080
make dev-api

# 终端 2 —— 前端 :5173
make dev-web
```

想一条命令起两个，加 `-j2`：

```bash
make -j2 dev
```

> 别只写 `make dev`——make 默认串行执行依赖，前端 dev server 会占住终端，后端的 `make dev-api` 永远轮不上。

**没装 make**（Windows 上很常见）就直接敲等价命令：

```bash
go run cmd/server/main.go -config configs/config.yaml    # 后端 :8080
cd web && npm run dev                                    # 前端 :5173，/api 自动代理到 :8080
```

打开 <http://localhost:5173>，点**注册**。注册会一步创建租户 + 管理员账号，不需要初始化脚本或种子数据。

### 5. Makefile 速查

| 命令 | 等价操作 |
|---|---|
| `make -j2 dev` | 前后端一起起（不加 `-j2` 只会起前端） |
| `make dev-api` / `make dev-web` | 单独起后端 / 前端 |
| `make tidy` / `make install-web` | 装后端 / 前端依赖 |
| `make build` | 前端 → `web/dist/`，后端 → `dist/server` |
| `make run` | 跑已构建的 `dist/server` |
| `make test` | `go test ./...` |
| `make check` | build + vet + test，提交前跑这个 |
| `make fmt` | `gofmt -w cmd internal pkg` |
| `make clean` | 删 `dist/`、`node_modules/`、`web/dist/` |

**生产构建：**前端是独立静态 SPA，后端只提供 API，两者分开部署。

```bash
make build-web                    # → web/dist/
go build -o dist/server cmd/server/main.go
```

Nginx 侧只需 SPA 回退 + `/api` 反代：

```nginx
location / { try_files $uri $uri/ /index.html; }
location /api/ { proxy_pass http://127.0.0.1:8080; proxy_set_header Host $host; }
```

---

## 长什么样

<!-- TODO: 三张截图放在 docs/images/ 下，然后取消下面的注释
![登录](docs/images/login.png)
![仪表盘](docs/images/dashboard.png)
![智能问数](docs/images/nlq.png)
-->

截图待补。想看效果直接按上面三步跑，比看图快。

---

## 已经有的东西

**业务模块**（后端 + 前端页面都是完整的，不是只有接口）

| 模块 | 能力 | 最低角色 |
|---|---|---|
| 认证 / 租户 | 注册即建租户 + 管理员、登录、双令牌刷新、登出、改密 | 公开 / 登录用户 |
| 仪表盘 | 订单、库存、金额概览（ECharts） | staff |
| 用户管理 | 租户内用户增删改查 | admin |
| 商品 / 分类 | SPU 级商品主数据、分类树 | manager |
| 仓库 / 库存 | 多仓库存、入库、出库、调拨、库存流水 | manager |
| 盘点 | 盘点单、差异录入、差异过账 | manager |
| 订单 | 创建、明细、状态流转、修改历史（审计流水） | staff |
| 采购单 | 创建、确认入库（自动增库存 + 写流水）、状态流转 | manager |
| 客户 / 供应商 | 主数据维护 | manager |
| 财务 | 应收 / 应付台账、收款登记、核销、导出 | manager |
| 智能问数 | 自然语言 → 只读 SQL → 中文答复（[详见](docs/nlq.md)） | staff |

**工程侧**

- **分层架构**：`handler → service → repository → model`，依赖注入集中在 `internal/router/router.go` 一个文件里
- **多租户**：所有业务表带 `tenant_id` + GORM 软删除，仓储层强制注入租户条件
- **鉴权**：JWT AccessToken（2h）+ RefreshToken（168h），前端过期自动续期
- **i18n**：`zh-CN.ts` / `en-US.ts` 双文件同 key，**漏翻一个 key 直接编译失败**（见下）
- **样式**：每页一个文件夹，`Xxx.tsx` + `Xxx.less`，根节点唯一作用域类，不抽共享 css
- **测试**：9 个测试包，覆盖 NLQ 的 SQL 校验器、库存/采购/盘点业务、配置加载

---

## 四个值得看的设计取舍

### 1. 租户隔离不靠「每个查询记得加 where」

靠自觉一定会漏。这里是三层拦：

```
model 层    所有业务实体强制带 TenantID int64
repository  仓储层统一注入 tenant_id 条件，handler 拿不到裸 DB
NLQ 层      模型输出的 SQL 用哨兵 __TID__ 占位，由服务端替换成当前租户 ID
            模型既拿不到、也改不了这个值
```

第三层是重点。在 Text-to-SQL 场景里，把 `tenant_id` 交给模型填是必错的——它会编。用哨兵占位、服务端替换、再扫描一遍是否出现硬编码的其他租户条件，才是能防住的做法。

### 2. 让「漏翻译」变成编译错误

i18n 最常见的死法是：中文加了 key，英文忘了，上线后英文用户看到一片空白。

这里的做法是让 TypeScript 兜住：

```ts
// zh-CN.ts —— 唯一真源
export const zhCN = { common: { save: '保存' } }
export type Dict = typeof zhCN

// en-US.ts —— 少一个 key 就 tsc 报错
const enUS: Dict = { common: { save: 'Save' } }
```

`tsc -b` 在 `npm run build` 里，所以漏翻的 PR 根本进不了主干。运行时还有一条兜底链：**当前语言 → 中文 → key 本身**，绝不出现空白。

> 一个已知缺口：`t('xxx')` 的调用是运行时解析的，`tsc` 管不到 key 拼错。要补可以在 `t` 上加泛型约束，成本不高，没做。

### 3. 智能问数的安全闸门

自然语言查库最危险的不是查错，是**查穿**——问到别的租户，或者被 `DROP` 一下。

`POST /api/v1/nlq` 的链路上有四道闸：SQL 白名单、租户哨兵注入、多语句拦截、结果行数封顶，外加最多 4 轮的自我修正。完整规则见 **[docs/nlq.md](docs/nlq.md)**。

这里只说一个踩过的坑：**MySQL 5.7 不支持 CTE，也不支持 `->>`**。所以取 JSON 列成员必须写 `JSON_UNQUOTE(JSON_EXTRACT(NULLIF(col,''), '$.path'))`，`NULLIF` 那层不能省——空串会触发 `Invalid JSON text ... The document is empty`（错误 3141）。校验层现在会预拒绝 `-->` 并触发重写。

### 4. 依赖注入只有一个入口

新增一个模块要改 5 个文件，但**接线只在一个地方**：`internal/router/router.go` 的 `NewRouter`。没有全局单例、没有 init 里偷偷注册。

```go
// internal/router/router.go
userRepo := repository.NewUserRepository(db)
userSvc  := service.NewUserService(userRepo, tenantRepo)
userHdl  := handler.NewUserHandler(userSvc)
```

代价是 `NewRouter` 会比较长；收益是「这个接口到底走哪条路」永远只有一个地方能回答。

---

## 目录结构

```
.
├── cmd/server/main.go          入口：读配置 → 连库 → 起路由
├── internal/
│   ├── config/                 配置加载（yaml + 环境变量覆盖）
│   ├── db/                     连接 + AutoMigrate
│   ├── model/                  数据模型 & 请求/响应结构
│   ├── repository/             数据访问（interface + *DB 实现）
│   ├── service/                业务逻辑（唯一有事务的地方）
│   ├── handler/                HTTP 处理（校验 → 调 service → 统一响应）
│   ├── middleware/             CORS / Recovery / Logger / Auth / RequireRole
│   ├── nlq/                    智能问数：模板、自由 SQL 校验、LLM 客户端
│   └── router/router.go        所有依赖注入与路由注册
├── pkg/
│   ├── response/               统一响应格式 {code, message, data}
│   └── logger/                 结构化日志
├── configs/config.example.yaml 配置模板（复制成 config.yaml 再改）
├── web/                        React 前端
│   └── src/{api,auth,components,hooks,i18n,layouts,pages,store,types,utils}
└── docker-compose.yml          仅 MySQL，方便本地起库
```

---

## 配置

```bash
cp configs/config.example.yaml configs/config.yaml
```

所有值都能被环境变量覆盖，**优先级高于配置文件**：

| 环境变量 | 覆盖字段 |
|---|---|
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` | `database.*` |
| `JWT_SECRET` | `jwt.secret` |
| `LLM_PROVIDER` / `LLM_MODEL` / `LLM_BASE_URL` / `LLM_API_KEY` / `LLM_ENABLED` | `llm.*` |
| `TAVILY_API_KEY` / `NLQ_WEB_SEARCH` | 联网搜索 |
| `NLQ_ALLOW_FREE_SQL` / `NLQ_USE_TEMPLATES` | NLQ 开关 |

大模型支持本地 Ollama 和任何 OpenAI 兼容端点（DeepSeek / 通义千问 / 本机 Ollama 的兼容模式），业务代码只依赖 `internal/nlq/llm.go` 里的 `LLM` 接口，换模型不用改代码。配置示例见 `configs/config.example.yaml` 的注释。

> ⚠️ `configs/config.yaml` 已在 `.gitignore` 里。`jwt.secret` 和数据库密码**别提交**，生产环境用环境变量注入。`config.example.yaml` 里全是占位值。

---

## API

统一前缀 `/api/v1`，统一响应 `{ "code": 0, "message": "success", "data": {} }`。

| 分组 | 端点 | 权限 |
|---|---|---|
| 认证 | `POST /auth/register` `/auth/login` `/auth/refresh` | 公开 |
| 账户 | `POST /auth/logout`、`GET /auth/me`、`PUT /auth/profile` `/auth/password` | 登录用户 |
| 仪表盘 | `GET /dashboard` | 登录用户 |
| 智能问数 | `POST /nlq`（只读，见 [docs/nlq.md](docs/nlq.md)） | 登录用户 |
| 用户 | `GET/POST /users`、`GET/PUT/DELETE /users/:id` | admin |
| 业务资源 | `/warehouses` `/categories` `/products` `/customers` `/suppliers` | manager 起 |
| 库存 | `POST /inventories/stock-in`、`GET /inventories` `/inventories/history` | manager 起 |
| 盘点 | `/stocktakes`（含差异过账） | manager 起 |
| 订单 | `/orders`、`PUT /orders/:id/status`、`GET /orders/:id/history` | staff 起 |
| 采购 | `/purchase-orders`、`POST /purchase-orders/:id/confirm` | manager 起 |
| 财务 | `/finance/*` | manager 起 |

`RequireRole(...)` 必须挂在 `AuthMiddleware` 之后。完整的 96 条路由见 `internal/router/router.go`。

---

## 已知限制

写在这里是为了让你少踩，不是为了免责。

- **以 MySQL 5.7 为基准**。不支持 CTE、窗口函数、`->>`。NLQ 的 SQL 全用 `JSON_EXTRACT` 兼容写法。PostgreSQL 驱动虽然接了，但没有在 PG 上跑过完整业务。
- **前端没嵌进二进制**。`make build-api` 里虽然写了「将前端静态文件嵌入」，实际没有 `embed`，产物是纯 API 服务，前端要单独托管。
- **`database.driver` 设成 `none` / `memory` 时没有内存仓储**。服务能起，但所有依赖数据的接口都不可用，只适合纯逻辑调试。
- **没有 CI**。测试要手动 `make test`。
- **不做**：审批流、成本核算、批次/序列号、多计量单位、财务凭证、审计合规报表。这些是 ERP 的核心，也是它现在不是 ERP 的原因。

---

## 扩展

**新增后端模块**——改 5 个文件：

1. `internal/model/`：定义模型（记得带 `TenantID int64` 和 `gorm.DeletedAt`）
2. `internal/repository/`：定义 interface + GORM 实现（查询必须带租户条件）
3. `internal/service/`：业务逻辑
4. `internal/handler/`：参数校验 + 调 service + 统一响应
5. `internal/router/router.go`：注入依赖，按角色注册路由

**新增前端页面**——改 5 个文件：

1. `web/src/pages/Xxx/Xxx.tsx` + `Xxx.less`（根节点用唯一作用域类 `.xxx-page`）
2. `web/src/api/xxx.ts`
3. `web/src/types/index.ts`
4. `web/src/App.tsx` 加 `<Route>`
5. `web/src/layouts/MainLayout.tsx` 的 `menuItems` 加菜单，文案走 `t('menu.xxx')`
6. 文案记得在 `zh-CN.ts` 和 `en-US.ts` **相同路径**各补一份——漏了编译不过

---

## License

[MIT](LICENSE)

---

<p align="center"><sub>如果这套东西帮你省了两天，点个 star 就行；缺什么功能可以开 issue，但不保证实现。</sub></p>
