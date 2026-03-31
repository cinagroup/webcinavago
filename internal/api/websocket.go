package api

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/go-virtualbox-web/internal/vbox"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源
	},
}

// WebSocketMessage WebSocket 消息
type WebSocketMessage struct {
	Type      string      `json:"type"`
	Timestamp int64       `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// VMStateChange 虚拟机状态变化
type VMStateChange struct {
	VMID      string `json:"vm_id"`
	Name      string `json:"name"`
	OldState  string `json:"old_state"`
	NewState  string `json:"new_state"`
	Timestamp int64  `json:"timestamp"`
}

// Client WebSocket 客户端
type Client struct {
	conn   *websocket.Conn
	hub    *Hub
	mu     sync.Mutex
	vmID   string // 监听的虚拟机 ID，空表示监听所有
}

// Hub 客户端中心
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan *WebSocketMessage
	logger     *zap.Logger
	vboxConn   *vbox.Connector
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewHub 创建 Hub
func NewHub(logger *zap.Logger, vboxConn *vbox.Connector) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *WebSocketMessage, 256),
		logger:     logger,
		vboxConn:   vboxConn,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Run 运行 Hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			h.logger.Info("WebSocket 客户端已连接", zap.Int("total", len(h.clients)))

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.conn.Close()
				h.logger.Info("WebSocket 客户端已断开", zap.Int("total", len(h.clients)))
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}

		case <-h.ctx.Done():
			return
		}
	}
}

// Broadcast 广播消息
func (h *Hub) Broadcast(msg *WebSocketMessage) {
	select {
	case h.broadcast <- msg:
	default:
	}
}

// Shutdown 关闭 Hub
func (h *Hub) Shutdown() {
	h.cancel()
	for client := range h.clients {
		client.conn.Close()
		delete(h.clients, client)
	}
}

// 添加 send 通道到 Client
type Client struct {
	conn   *websocket.Conn
	hub    *Hub
	send   chan *WebSocketMessage
	mu     sync.Mutex
	vmID   string
}

// handleWebSocket 处理 WebSocket 连接
func handleWebSocket(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	hub := NewHub(logger, vboxConn)
	go hub.Run()

	// 启动状态监控
	go h.monitorVMStates(hub, vboxConn, logger)

	return func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			logger.Error("WebSocket 升级失败", zap.Error(err))
			return
		}

		client := &Client{
			conn: conn,
			hub:  hub,
			send: make(chan *WebSocketMessage, 256),
			vmID: c.Query("vm_id"), // 可选：监听特定虚拟机
		}

		client.hub.register <- client

		// 发送欢迎消息
		welcomeMsg := &WebSocketMessage{
			Type:      "welcome",
			Timestamp: time.Now().UnixMilli(),
			Data: map[string]interface{}{
				"message": "已连接到 VirtualBox WebSocket",
				"vm_id":   client.vmID,
			},
		}
		client.send <- welcomeMsg

		// 读取消息
		go client.readPump(logger)
		// 写入消息
		go client.writePump(logger)
	}
}

// readPump 读取客户端消息
func (c *Client) readPump(logger *zap.Logger) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("WebSocket 读取错误", zap.Error(err))
			}
			break
		}

		// 处理客户端消息（心跳等）
		logger.Debug("收到 WebSocket 消息", zap.String("message", string(message)))
	}
}

// writePump 写入消息到客户端
func (c *Client) writePump(logger *zap.Logger) {
	defer func() {
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.mu.Lock()
			err := c.conn.WriteJSON(message)
			c.mu.Unlock()

			if err != nil {
				logger.Error("WebSocket 写入错误", zap.Error(err))
				return
			}

		case <-c.hub.ctx.Done():
			return
		}
	}
}

// monitorVMStates 监控虚拟机状态变化
func (h *Hub) monitorVMStates(hub *Hub, vboxConn *vbox.Connector, logger *zap.Logger) {
	// 记录上次的状态
	lastStates := make(map[string]string)
	ticker := time.NewTicker(5 * time.Second) // 每 5 秒检查一次
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if !vboxConn.IsConnected() {
				continue
			}

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			vms, err := vboxConn.GetMachines(ctx)
			cancel()

			if err != nil {
				logger.Warn("获取虚拟机列表失败", zap.Error(err))
				continue
			}

			// 检查状态变化
			for _, vm := range vms {
				oldState, exists := lastStates[vm.ID]
				if !exists || oldState != string(vm.State) {
					// 状态发生变化
					msg := &WebSocketMessage{
						Type:      "vm_state_change",
						Timestamp: time.Now().UnixMilli(),
						Data: VMStateChange{
							VMID:      vm.ID,
							Name:      vm.Name,
							OldState:  oldState,
							NewState:  string(vm.State),
							Timestamp: time.Now().UnixMilli(),
						},
					}
					hub.Broadcast(msg)
					logger.Info("虚拟机状态变化",
						zap.String("vm", vm.Name),
						zap.String("old", oldState),
						zap.String("new", string(vm.State)))
				}
				lastStates[vm.ID] = string(vm.State)
			}

			// 清理已删除的虚拟机
			currentIDs := make(map[string]bool)
			for _, vm := range vms {
				currentIDs[vm.ID] = true
			}
			for id := range lastStates {
				if !currentIDs[id] {
					delete(lastStates, id)
				}
			}

		case <-h.ctx.Done():
			return
		}
	}
}
