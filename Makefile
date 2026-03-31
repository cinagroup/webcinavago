.PHONY: build run test clean docker-build docker-run frontend-build help

# 变量
BINARY_NAME=vboxweb
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)"

# 默认目标
all: build

# 帮助
help:
	@echo "Go VirtualBox Web - Makefile 帮助"
	@echo ""
	@echo "可用目标:"
	@echo "  build        编译后端"
	@echo "  run          运行后端（开发模式）"
	@echo "  test         运行测试"
	@echo "  clean        清理构建产物"
	@echo "  frontend-build  构建前端"
	@echo "  frontend-dev    前端开发服务器"
	@echo "  docker-build    构建 Docker 镜像"
	@echo "  docker-run      运行 Docker 容器"
	@echo "  lint         代码检查"
	@echo ""

# 编译后端
build:
	@echo "编译后端..."
	@go build $(LDFLAGS) -o $(BINARY_NAME) ./cmd/server
	@echo "✓ 编译完成：$(BINARY_NAME)"

# 运行后端
run:
	@echo "启动开发服务器..."
	@go run $(LDFLAGS) ./cmd/server -config config.yaml

# 运行测试
test:
	@echo "运行测试..."
	@go test -v -race -cover ./...

# 清理
clean:
	@echo "清理构建产物..."
	@rm -f $(BINARY_NAME)
	@rm -rf web/dist
	@echo "✓ 清理完成"

# 构建前端
frontend-build:
	@echo "构建前端..."
	@cd web && npm install && npm run build
	@echo "✓ 前端构建完成"

# 前端开发服务器
frontend-dev:
	@cd web && npm install && npm run dev

# 完整构建（前端 + 后端）
build-all: frontend-build build
	@echo "✓ 完整构建完成"

# 构建 Docker 镜像
docker-build:
	@echo "构建 Docker 镜像..."
	@docker build -t go-virtualbox-web:$(VERSION) -f deploy/docker/Dockerfile .
	@echo "✓ Docker 镜像构建完成"

# 运行 Docker 容器
docker-run:
	@echo "运行 Docker 容器..."
	@docker-compose -f deploy/docker-compose.yml up -d
	@echo "✓ Docker 容器已启动"

# 停止 Docker 容器
docker-stop:
	@docker-compose -f deploy/docker-compose.yml down

# 代码检查
lint:
	@echo "代码检查..."
	@go vet ./...
	@gofmt -l .
	@echo "✓ 检查完成"

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...
	@echo "✓ 格式化完成"

# 安装依赖
deps:
	@echo "安装后端依赖..."
	@go mod download
	@echo "安装前端依赖..."
	@cd web && npm install
	@echo "✓ 依赖安装完成"

# 生成配置文件
gen-config:
	@echo "生成配置文件..."
	@cp config.yaml-example config.yaml
	@echo "✓ 配置文件已生成：config.yaml"

# 初始化项目
init: deps gen-config
	@echo ""
	@echo "======================================"
	@echo "项目初始化完成！"
	@echo ""
	@echo "下一步:"
	@echo "1. 编辑 config.yaml 配置 VirtualBox 连接"
	@echo "2. 确保 vboxwebsrv 服务已启动"
	@echo "3. 运行 'make build-all' 编译项目"
	@echo "4. 运行 './$(BINARY_NAME)' 启动服务"
	@echo "======================================"
