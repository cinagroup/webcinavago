# Go VirtualBox Web

基于 Go 语言重写的 VirtualBox Web 管理界面，替代原 phpVirtualBox 项目。

## 特性

- ✅ **高性能** - Go 编译型语言，并发能力强
- ✅ **单文件部署** - 零依赖，二进制直接运行
- ✅ **现代前端** - Vue 3 + TypeScript + Element Plus
- ✅ **实时通信** - WebSocket 推送 VM 状态变化
- ✅ **多认证支持** - Builtin/LDAP/AD/MySQL
- ✅ **多服务器** - 同时管理多个 VirtualBox 主机

## 技术栈

### 后端
- **语言:** Go 1.24+
- **Web 框架:** Gin
- **SOAP 客户端:** 自定义 VirtualBox SOAP 封装
- **数据库:** SQLite (可选 MySQL/PostgreSQL)
- **日志:** Zap
- **配置:** Viper

### 前端
- **框架:** Vue 3.4+
- **语言:** TypeScript 5+
- **UI 库:** Element Plus
- **构建:** Vite

## 快速开始

### 前置条件

1. 安装 VirtualBox 7.2+
2. 启动 vboxwebsrv 服务：
```bash
# Linux
vboxwebsrv -H 127.0.0.1 -p 18083

# Windows (以管理员运行)
"C:\Program Files\Oracle\VirtualBox\vboxwebsrv.exe" -H 127.0.0.1 -p 18083
```

### 编译运行

```bash
# 后端
cd go-virtualbox-web
go build -o vboxweb ./cmd/server
./vboxweb

# 前端
cd web
npm install
npm run build
```

### Docker 部署

```bash
docker-compose up -d
```

访问 http://localhost:8080

## 默认账号

- 用户名：`admin`
- 密码：`admin`

**⚠️ 首次登录后请立即修改密码**

## 配置文件

```yaml
# config.yaml
server:
  port: 8080
  mode: release

vbox:
  host: 127.0.0.1
  port: 18083
  username: vbox
  password: pass

auth:
  type: builtin
  session_timeout: 24h

database:
  type: sqlite
  path: ./data/vboxweb.db
```

## API 文档

详见 [docs/API.md](docs/API.md)

## 项目结构

```
go-virtualbox-web/
├── cmd/
│   └── server/          # 主程序入口
├── internal/
│   ├── api/            # HTTP API 处理器
│   ├── auth/           # 认证模块
│   ├── config/         # 配置管理
│   ├── vbox/           # VirtualBox 业务逻辑
│   └── types/          # 数据类型定义
├── pkg/
│   ├── soap/           # SOAP 客户端封装
│   └── util/           # 工具函数
├── web/
│   ├── src/            # Vue 前端源码
│   └── public/         # 静态资源
├── deploy/
│   ├── docker/         # Docker 配置
│   └── systemd/        # systemd 服务配置
└── docs/               # 文档
```

## 开发进度

- [ ] SOAP 接口封装
- [ ] 用户认证系统
- [ ] 虚拟机管理 API
- [ ] 前端界面
- [ ] WebSocket 实时推送
- [ ] 多服务器支持
- [ ] 文件浏览器
- [ ] 快照管理
- [ ] 虚拟磁盘管理

## License

GPLv3

## 致谢

本项目灵感来源于 [phpVirtualBox](https://github.com/phpvirtualbox/phpvirtualbox)
