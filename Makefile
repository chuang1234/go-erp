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
