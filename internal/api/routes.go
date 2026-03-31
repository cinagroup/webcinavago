package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/go-virtualbox-web/internal/auth"
	"github.com/go-virtualbox-web/internal/vbox"
)

// RegisterRoutes 注册 API 路由
func RegisterRoutes(r *gin.Engine, authManager *auth.Manager, vboxConn *vbox.Connector, logger *zap.Logger) {
	// API 路由组
	api := r.Group("/api")
	{
		// 公开接口
		public := api.Group("/v1")
		{
			public.POST("/login", handleLogin(authManager, logger))
			public.POST("/register", handleRegister(authManager, logger))
		}

		// 需要认证的接口
		protected := api.Group("/v1")
		protected.Use(authMiddleware(authManager, logger))
		{
			// 用户相关
			protected.GET("/user", handleGetUser(authManager, logger))
			protected.PUT("/user/password", handleChangePassword(authManager, logger))
			protected.POST("/logout", handleLogout(authManager, logger))

			// 主机信息
			protected.GET("/host", handleGetHostInfo(vboxConn, logger))

			// 虚拟机管理
			protected.GET("/vms", handleListVMs(vboxConn, logger))
			protected.GET("/vms/:id", handleGetVM(vboxConn, logger))
			protected.POST("/vms", handleCreateVM(vboxConn, logger))
			protected.PUT("/vms/:id", handleUpdateVM(vboxConn, logger))
			protected.DELETE("/vms/:id", handleDeleteVM(vboxConn, logger))
			
			// 虚拟机操作
			protected.POST("/vms/:id/start", handleStartVM(vboxConn, logger))
			protected.POST("/vms/:id/stop", handleStopVM(vboxConn, logger))
			protected.POST("/vms/:id/reset", handleResetVM(vboxConn, logger))
			protected.POST("/vms/:id/pause", handlePauseVM(vboxConn, logger))
			protected.POST("/vms/:id/resume", handleResumeVM(vboxConn, logger))
			protected.POST("/vms/:id/save", handleSaveVM(vboxConn, logger))
			
			// 克隆
			protected.POST("/vms/:id/clone", handleCloneVM(vboxConn, logger))

			// 快照
			protected.GET("/vms/:id/snapshots", handleListSnapshots(vboxConn, logger))
			protected.POST("/vms/:id/snapshots", handleTakeSnapshot(vboxConn, logger))
			protected.DELETE("/vms/:id/snapshots/:snapshotId", handleDeleteSnapshot(vboxConn, logger))
			protected.POST("/vms/:id/snapshots/:snapshotId/restore", handleRestoreSnapshot(vboxConn, logger))

			// 操作系统类型
			protected.GET("/os-types", handleGetOSTypes(vboxConn, logger))
		}
	}

	// WebSocket 路由
	r.GET("/ws/events", handleWebSocket(vboxConn, logger))
}

// authMiddleware 认证中间件
func authMiddleware(authManager *auth.Manager, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.GetHeader("X-Session-ID")
		if sessionID == "" {
			// 尝试从 Cookie 获取
			cookie, err := c.Cookie("session_id")
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权"})
				c.Abort()
				return
			}
			sessionID = cookie
		}

		session, err := authManager.ValidateSession(sessionID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "会话无效或已过期"})
			c.Abort()
			return
		}

		// 将会话信息存入上下文
		c.Set("session", session)
		c.Set("user_id", session.UserID)
		c.Set("username", session.Username)
		c.Set("admin", session.Admin)

		c.Next()
	}
}

// API 响应结构
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
	})
}

func error(c *gin.Context, status int, message string) {
	c.JSON(status, APIResponse{
		Success: false,
		Error:   message,
	})
}
