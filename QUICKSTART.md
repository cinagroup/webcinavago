# 快速开始指南

## 前置条件

### 1. 安装 VirtualBox

确保已安装 **VirtualBox 7.2+**：

- [Windows 下载](https://www.virtualbox.org/wiki/Downloads)
- [Linux 下载](https://www.virtualbox.org/wiki/Linux_Downloads)
- [macOS 下载](https://www.virtualbox.org/wiki/Downloads)

### 2. 启动 vboxwebsrv 服务

**Linux:**
```bash
# 手动启动
vboxwebsrv -H 127.0.0.1 -p 18083

# 或设置为系统服务
sudo systemctl enable vboxweb-service
sudo systemctl start vboxweb-service
```

**Windows:**
```cmd
# 以管理员身份运行
"C:\Program Files\Oracle\VirtualBox\vboxwebsrv.exe" -H 127.0.0.1 -p 18083
```

**macOS:**
```bash
# 手动启动
vboxwebsrv -H 127.0.0.1 -p 18083
```

### 3. 安装 Go 和 Node.js

- **Go 1.24+**: https://go.dev/dl/
- **Node.js 20+**: https://nodejs.org/

验证安装：
```bash
go version  # 应显示 go version go1.24.x
node -v     # 应显示 v20.x.x
npm -v      # 应显示 10.x.x
```

---

## 方式一：Docker 部署（推荐）

### 1. 克隆项目
```bash
git clone https://github.com/go-virtualbox-web.git
cd go-virtualbox-web
```

### 2. 配置
```bash
# 复制配置文件
cp config.yaml-example config.yaml

# 编辑配置（如果需要）
vim config.yaml
```

### 3. 启动服务
```bash
# 使用 Docker Compose
docker-compose -f deploy/docker-compose.yml up -d

# 查看日志
docker-compose logs -f
```

### 4. 访问
打开浏览器访问：http://localhost:8080

**默认账号:** `admin` / `admin`

---

## 方式二：源码编译

### 1. 克隆项目
```bash
git clone https://github.com/go-virtualbox-web.git
cd go-virtualbox-web
```

### 2. 初始化项目
```bash
# 安装依赖并生成配置文件
make init
```

### 3. 配置
```bash
# 编辑配置文件
vim config.yaml

# 确保 vbox 配置正确
vbox:
  host: 127.0.0.1
  port: 18083
  username: vbox
  password: pass
```

### 4. 编译
```bash
# 编译前端和后端
make build-all

# 或仅编译后端
make build
```

### 5. 运行
```bash
# 启动服务
./vboxweb -config config.yaml

# 或使用 make
make run
```

### 6. 访问
打开浏览器访问：http://localhost:8080

**默认账号:** `admin` / `admin`

---

## 方式三：开发模式

### 1. 启动后端（热重载）
```bash
# 安装 air（Go 热重载工具）
go install github.com/air-verse/air@latest

# 启动开发服务器
air -c .air.toml
```

### 2. 启动前端（热重载）
```bash
cd web
npm install
npm run dev
```

### 3. 访问
打开浏览器访问：http://localhost:3000

---

## 故障排查

### 问题 1: 无法连接 VirtualBox

**错误信息:** `连接 VirtualBox 失败`

**解决方案:**
1. 确认 vboxwebsrv 已启动
2. 检查端口 18083 是否被占用
3. 确认防火墙允许连接
4. 检查 config.yaml 中的主机地址和端口

```bash
# 检查 vboxwebsrv 是否运行
ps aux | grep vboxwebsrv

# 检查端口
netstat -tlnp | grep 18083
```

### 问题 2: 登录失败

**错误信息:** `用户名或密码错误`

**解决方案:**
1. 默认账号是 `admin` / `admin`
2. 如果修改过密码，使用 recovery 工具重置
3. 检查数据库文件权限

### 问题 3: 前端无法连接后端

**错误信息:** `网络错误` 或 `502 Bad Gateway`

**解决方案:**
1. 确认后端服务已启动
2. 检查前端代理配置（vite.config.ts）
3. 清除浏览器缓存

### 问题 4: Docker 无法启动

**错误信息:** `Cannot start service`

**解决方案:**
```bash
# 查看日志
docker-compose logs

# 重新构建
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

---

## 下一步

- 📖 阅读 [API 文档](docs/API.md)
- 📋 查看 [开发计划](PROJECT_PLAN.md)
- 🔧 修改 [配置文件](config.yaml-example)
- 🐛 报告问题到 GitHub Issues

---

## 常见问题

### Q: 支持哪些 VirtualBox 版本？
A: 目前支持 VirtualBox 7.2.x，正在添加 7.1.x 支持。

### Q: 可以在 Windows 上运行吗？
A: 可以，后端和前端都支持 Windows。Docker 部署需要 Docker Desktop。

### Q: 如何修改默认密码？
A: 登录后在「设置」->「账户」中修改密码。

### Q: 支持多用户吗？
A: 支持。管理员可以在「设置」->「用户管理」中添加用户。

### Q: 如何备份数据？
A: 备份 `data/` 目录即可，包含用户数据库和配置文件。

---

**需要帮助？** 提交 Issue 到 GitHub 或查看 Wiki 文档。
