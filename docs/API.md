# API 文档

## 认证

### 登录
```http
POST /api/v1/login
Content-Type: application/json

{
  "username": "admin",
  "password": "admin"
}
```

响应：
```json
{
  "success": true,
  "data": {
    "session_id": "sess_xxx",
    "user": {
      "id": "admin-0000",
      "username": "admin",
      "admin": true
    }
  }
}
```

### 登出
```http
POST /api/v1/logout
X-Session-ID: sess_xxx
```

### 获取当前用户
```http
GET /api/v1/user
X-Session-ID: sess_xxx
```

### 修改密码
```http
PUT /api/v1/user/password
Content-Type: application/json
X-Session-ID: sess_xxx

{
  "old_password": "admin",
  "new_password": "newpassword123"
}
```

## 主机信息

### 获取主机信息
```http
GET /api/v1/host
X-Session-ID: sess_xxx
```

响应：
```json
{
  "success": true,
  "data": {
    "os": "Linux",
    "os_version": "5.15.0",
    "architecture": "x86_64",
    "cpu_count": 8,
    "cpu_speed": 3200,
    "memory_size": 34359738368,
    "memory_available": 17179869184,
    "vbox_version": "7.2.0",
    "vbox_revision": "r123456"
  }
}
```

## 虚拟机管理

### 获取虚拟机列表
```http
GET /api/v1/vms
X-Session-ID: sess_xxx
```

### 获取虚拟机详情
```http
GET /api/v1/vms/{id}
X-Session-ID: sess_xxx
```

### 创建虚拟机
```http
POST /api/v1/vms
Content-Type: application/json
X-Session-ID: sess_xxx

{
  "name": "MyVM",
  "os_type_id": "Ubuntu_64",
  "memory_size": 2048,
  "vram_size": 128,
  "cpu_count": 2,
  "cpu_execution_cap": 100,
  "hard_disks": [
    {
      "controller": "SATA",
      "port": 0,
      "device": 0,
      "size": 21474836480
    }
  ],
  "network_adapters": [
    {
      "slot": 0,
      "enabled": true,
      "attachment": "NAT"
    }
  ]
}
```

### 更新虚拟机配置
```http
PUT /api/v1/vms/{id}
Content-Type: application/json
X-Session-ID: sess_xxx

{
  "memory_size": 4096,
  "cpu_count": 4
}
```

### 删除虚拟机
```http
DELETE /api/v1/vms/{id}?removeFiles=true
X-Session-ID: sess_xxx
```

## 虚拟机操作

### 启动虚拟机
```http
POST /api/v1/vms/{id}/start
X-Session-ID: sess_xxx
```

### 停止虚拟机
```http
POST /api/v1/vms/{id}/stop?force=false
X-Session-ID: sess_xxx
```

### 重置虚拟机
```http
POST /api/v1/vms/{id}/reset
X-Session-ID: sess_xxx
```

### 暂停虚拟机
```http
POST /api/v1/vms/{id}/pause
X-Session-ID: sess_xxx
```

### 恢复虚拟机
```http
POST /api/v1/vms/{id}/resume
X-Session-ID: sess_xxx
```

### 保存虚拟机状态
```http
POST /api/v1/vms/{id}/save
X-Session-ID: sess_xxx
```

### 克隆虚拟机
```http
POST /api/v1/vms/{id}/clone
Content-Type: application/json
X-Session-ID: sess_xxx

{
  "name": "MyVM-Clone",
  "clone_type": "full",
  "reassign_mac": true
}
```

## 快照管理

### 获取快照列表
```http
GET /api/v1/vms/{id}/snapshots
X-Session-ID: sess_xxx
```

### 创建快照
```http
POST /api/v1/vms/{id}/snapshots
Content-Type: application/json
X-Session-ID: sess_xxx

{
  "name": "Snapshot 1",
  "description": "Before update"
}
```

### 删除快照
```http
DELETE /api/v1/vms/{id}/snapshots/{snapshotId}
X-Session-ID: sess_xxx
```

### 恢复快照
```http
POST /api/v1/vms/{id}/snapshots/{snapshotId}/restore
X-Session-ID: sess_xxx
```

## 操作系统类型

### 获取所有操作系统类型
```http
GET /api/v1/os-types
X-Session-ID: sess_xxx
```

## WebSocket

### 连接 WebSocket
```
ws://localhost:8080/ws/events
```

用于接收虚拟机状态变化的实时推送。

## 错误响应

所有错误响应格式：
```json
{
  "success": false,
  "error": "错误信息"
}
```

常见 HTTP 状态码：
- `200` - 成功
- `400` - 请求参数错误
- `401` - 未授权（会话无效或过期）
- `403` - 禁止访问
- `404` - 资源不存在
- `500` - 服务器内部错误
