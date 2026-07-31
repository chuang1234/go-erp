# Go Web App

Go (Gin) + React (Vite + TypeScript + Ant Design) 全栈 Web 项目脚手架，具备清晰的分层架构和良好的可扩展性。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端框架 | Gin v1.12 |
| 前端框架 | React 18 + TypeScript |
| UI 组件库 | Ant Design 5 |
| 构建工具 | Vite 6 |
| 路由 | React Router 6 |
| HTTP 客户端 | Axios |

## 项目结构

```
.
├── cmd/
│   └── server/
│       └── main.go              # 程序入口
├── internal/                     # 后端内部代码（不可外部引用）
│   ├── config/                  # 配置加载
│   ├── handler/                 # HTTP 处理器（接收请求、返回响应）
│   ├── service/                 # 业务逻辑层
│   ├── repository/              # 数据访问层
│   ├── model/                   # 数据模型 & 请求/响应结构
│   ├── middleware/              # 中间件（CORS、Recovery、Logger）
│   └── router/                  # 路由注册
├── pkg/                          # 可复用工具包
│   ├── response/                # 统一响应格式
│   └── logger/                  # 日志工具
├── configs/
│   └── config.yaml              # 配置文件
├── web/                          # React 前端
│   ├── src/
│   │   ├── api/                 # API 请求封装
│   │   ├── components/          # 通用组件
│   │   ├── hooks/               # 自定义 Hooks
│   │   ├── layouts/             # 布局组件
│   │   ├── pages/               # 页面组件
│   │   ├── types/               # TypeScript 类型定义
│   │   ├── utils/               # 工具函数
│   │   ├── App.tsx              # 根组件 & 路由
│   │   ├── main.tsx             # 入口
│   │   └── index.css            # 全局样式
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts           # Vite 配置（含开发代理）
│   └── tsconfig.json
├── go.mod
├── go.sum
└── Makefile
```

## 快速开始

### 环境要求

- Go >= 1.21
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

# 终端 2：启动前端（监听 :5173，自动代理 /api 到后端）
cd web && npm run dev
```

浏览器访问 http://localhost:5173

### 3. 生产构建

```bash
# 构建前端
cd web && npm run build

# 构建后端
go build -o dist/server cmd/server/main.go

# 运行
./dist/server -config configs/config.yaml
```

或使用 Makefile：

```bash
make build    # 构建前后端
make run      # 运行
make dev      # 同时启动前后端开发服务
```

## 架构说明

### 后端分层架构

请求流向：`HTTP Request → Middleware → Router → Handler → Service → Repository → Response`

```
Handler     负责接收 HTTP 请求、参数校验、调用 Service、返回统一响应
Service     负责业务逻辑编排
Repository  负责数据持久化（默认 GORM + MySQL；driver 设为 none/memory 时回退内存实现）
```

依赖注入在 `internal/router/router.go` 中完成，新增模块只需：
1. 在 `model/` 定义模型
2. 在 `repository/` 实现数据访问
3. 在 `service/` 实现业务逻辑
4. 在 `handler/` 实现 HTTP 处理
5. 在 `router/` 注册路由

### 前端结构

```
api/          按模块组织 API 调用，统一通过 request.ts 处理拦截
pages/        页面级组件，对应路由
layouts/      布局组件
types/        全局类型定义
```

新增页面时：
1. 在 `pages/` 创建页面组件
2. 在 `App.tsx` 添加路由
3. 在 `layouts/MainLayout.tsx` 添加菜单项

## API 示例

内置 User 模块的完整 CRUD：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/api/v1/users?page=1&size=10` | 用户列表 |
| GET | `/api/v1/users/:id` | 用户详情 |
| POST | `/api/v1/users` | 创建用户 |
| PUT | `/api/v1/users/:id` | 更新用户 |
| DELETE | `/api/v1/users/:id` | 删除用户 |

### 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

## 扩展指南

### 新增一个后端模块（以「订单」为例）

1. **Model** — `internal/model/order.go`：定义 `Order` 结构体和请求/响应类型
2. **Repository** — `internal/repository/order_repo.go`：实现 `OrderRepository` 接口
3. **Service** — `internal/service/order_service.go`：实现业务逻辑
4. **Handler** — `internal/handler/order_handler.go`：实现 HTTP 处理器
5. **Router** — 在 `internal/router/router.go` 的 `registerRoutes` 中注入依赖并注册路由

### 新增一个前端页面

1. 在 `web/src/pages/` 创建组件
2. 在 `web/src/api/` 添加对应的 API 调用
3. 在 `web/src/types/index.ts` 添加类型定义
4. 在 `web/src/App.tsx` 添加 `<Route>`
5. 在 `web/src/layouts/MainLayout.tsx` 的 `menuItems` 中添加菜单

### 数据库配置（MySQL / PostgreSQL）

项目已集成 GORM，默认使用 MySQL，启动时自动建库（CREATE DATABASE IF NOT EXISTS）并自动迁移建表（AutoMigrate）。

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

- 若 `driver` 留空 / 设为 `none` / `memory`，则不使用数据库，自动回退到内存仓储（方便本地无 MySQL 直接跑）。
- 密码中若含 `@` 等特殊字符，配置里**原样填写即可**；DSN 由代码按 go-sql-driver 规则拼接（不要手动做 URL 转义，否则会认证失败）。

新增表：在 `internal/model/` 定义带 gorm 标签的结构体，并在 `internal/db/db.go` 的 `AutoMigrate` 中追加该模型即可，无需手写 SQL。

## 配置说明

配置文件位于 `configs/config.yaml`，支持：

- `server.port` / `server.mode` — 服务端口 / 运行模式 (debug|release)
- `database.driver` / `database.host` / `database.port` / `database.user` / `database.password` / `database.name` — 数据库配置（也可用 `DB_*` 环境变量覆盖）
- `log.level` / `log.format` / `log.output` — 日志配置

可通过 `-config` 参数指定自定义配置文件路径。
