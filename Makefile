.PHONY: all dev dev-web dev-api build build-web build-api clean run

# Go 相关
GO=go
GO_BIN=$(GO)
GO_LDFLAGS=-s -w

# 前端目录
WEB_DIR=web
# 输出目录
DIST_DIR=dist

# === 开发 ===

# 同时启动前后端开发服务
# 注意：make 默认串行执行依赖，前端 dev server 会一直阻塞，后端的 dev-api 轮不上。
#       真正要一起起，用 `make -j2 dev`。
dev: dev-web dev-api

# 启动后端开发服务
dev-api:
	$(GO_BIN) run cmd/server/main.go -config configs/config.yaml

# 启动前端开发服务
dev-web:
	cd $(WEB_DIR) && npm run dev

# === 构建 ===

# 构建前后端
build: build-web build-api

# 构建后端（将前端静态文件嵌入）
build-api: build-web
	$(GO_BIN) build -ldflags "$(GO_LDFLAGS)" -o $(DIST_DIR)/server cmd/server/main.go

# 构建前端
build-web:
	cd $(WEB_DIR) && npm install && npm run build

# === 运行 ===

# 运行已构建的服务
run:
	$(DIST_DIR)/server -config configs/config.yaml

# === 测试 ===

# 跑后端全部测试
test:
	$(GO_BIN) test ./...

# 格式化（-w 直接改文件）
fmt:
	gofmt -w cmd internal pkg

# 提交前自检：构建 → vet → 测试
check:
	$(GO_BIN) build ./...
	$(GO_BIN) vet ./...
	$(GO_BIN) test ./...

# === 清理 ===

clean:
	rm -rf $(DIST_DIR)
	rm -rf $(WEB_DIR)/node_modules
	rm -rf $(WEB_DIR)/dist

# === 依赖 ===

# 安装后端依赖
tidy:
	$(GO_BIN) mod tidy

# 安装前端依赖
install-web:
	cd $(WEB_DIR) && npm install
