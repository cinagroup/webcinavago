# 构建说明

## 环境要求

- Go 1.21+
- Node.js 20+
- VirtualBox 7.2+
- vboxwebsrv 服务

## 构建步骤

### 1. 后端编译

```bash
cd /root/.openclaw/workspace/go-virtualbox-web

# 下载依赖
go mod download

# 编译
go build -o vboxweb ./cmd/server
```

### 2. 前端构建

```bash
cd web

# 安装依赖
npm install

# 开发模式
npm run dev

# 生产构建
npm run build
```

### 3. 运行

```bash
# 启动 vboxwebsrv
vboxwebsrv -H 127.0.0.1 -p 18083

# 运行后端
./vboxweb -config config.yaml
```

访问 http://localhost:8080

## 已知问题

### /dev/null 错误

如果在编译时遇到 `open /dev/null: no such file or directory` 错误：

**原因：** 系统环境问题，/dev/null 设备文件不可用

**解决方案：**
```bash
# 检查 /dev/null 是否存在
ls -la /dev/null

# 如果不存在，创建它
sudo mknod -m 666 /dev/null c 1 3

# 或者重新挂载 /dev
sudo mount --remount /dev
```

### Go 版本问题

如果 Go 1.24 不可用，go.mod 已配置为 Go 1.21+，兼容 Go 1.21/1.22/1.23。

## Docker 构建

```bash
# 构建镜像
docker build -t go-virtualbox-web:latest -f deploy/docker/Dockerfile .

# 运行容器
docker run -d -p 8080:8080 \
  -v ./config:/app/config \
  -v ./data:/app/data \
  go-virtualbox-web:latest
```

或使用 Docker Compose：

```bash
docker-compose -f deploy/docker-compose.yml up -d
```

## 测试

```bash
# 运行测试
go test -v ./...

# 代码检查
go vet ./...

# 格式化
go fmt ./...
```

## 故障排查

### vboxwebsrv 连接失败

1. 确认 vboxwebsrv 已启动
2. 检查端口 18083 是否被占用
3. 确认防火墙设置
4. 检查 config.yaml 中的连接配置

### 前端构建失败

1. 清除 node_modules：`rm -rf node_modules`
2. 清除缓存：`npm cache clean --force`
3. 重新安装：`npm install`

### 认证失败

1. 默认账号：admin/admin
2. 检查数据库文件权限
3. 查看日志文件：`data/app.log`

---

**最后更新:** 2026-03-31
