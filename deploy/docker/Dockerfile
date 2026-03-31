# 构建阶段 - 前端
FROM node:20-alpine AS frontend-builder

WORKDIR /app/web

COPY web/package*.json ./
RUN npm install

COPY web/ ./
RUN npm run build

# 构建阶段 - 后端
FROM golang:1.24-alpine AS backend-builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 复制前端构建产物
COPY --from=frontend-builder /app/web/dist ./web/dist

# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o vboxweb ./cmd/server

# 运行阶段
FROM alpine:3.19

WORKDIR /app

# 安装运行时依赖
RUN apk add --no-cache ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai

# 复制二进制文件
COPY --from=backend-builder /app/vboxweb .

# 创建数据目录
RUN mkdir -p /app/config /app/data

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/host || exit 1

# 启动
CMD ["./vboxweb", "-config", "/app/config/config.yaml"]
