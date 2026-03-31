package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/go-virtualbox-web/internal/auth"
	"github.com/go-virtualbox-web/internal/types"
	"github.com/go-virtualbox-web/internal/vbox"
)

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// handleLogin 处理登录
func handleLogin(authManager *auth.Manager, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			error(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		session, err := authManager.Login(c.Request.Context(), req.Username, req.Password)
		if err != nil {
			logger.Warn("登录失败", zap.String("username", req.Username), zap.Error(err))
			error(c, http.StatusUnauthorized, err.Error())
			return
		}

		// 设置 Cookie
		c.SetCookie("session_id", session.ID, 86400, "/", "", false, true)

		success(c, gin.H{
			"session_id": session.ID,
			"user": gin.H{
				"id":       session.UserID,
				"username": session.Username,
				"admin":    session.Admin,
			},
		})
	}
}

// handleRegister 处理注册（仅首次或管理员）
func handleRegister(authManager *auth.Manager, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: 实现注册逻辑
		// 生产环境建议禁用公开注册
		error(c, http.StatusForbidden, "注册已禁用")
	}
}

// handleGetUser 获取当前用户信息
func handleGetUser(authManager *auth.Manager, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.GetHeader("X-Session-ID")
		if sessionID == "" {
			cookie, _ := c.Cookie("session_id")
			sessionID = cookie
		}

		user, err := authManager.GetUser(c.Request.Context(), sessionID)
		if err != nil {
			error(c, http.StatusUnauthorized, err.Error())
			return
		}

		success(c, user)
	}
}

// handleLogout 处理登出
func handleLogout(authManager *auth.Manager, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.GetHeader("X-Session-ID")
		if sessionID == "" {
			cookie, _ := c.Cookie("session_id")
			sessionID = cookie
		}

		if err := authManager.Logout(sessionID); err != nil {
			logger.Warn("登出失败", zap.Error(err))
		}

		c.SetCookie("session_id", "", -1, "/", "", false, true)
		success(c, nil)
	}
}

// handleChangePassword 修改密码
func handleChangePassword(authManager *auth.Manager, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.GetHeader("X-Session-ID")
		if sessionID == "" {
			cookie, _ := c.Cookie("session_id")
			sessionID = cookie
		}

		var req struct {
			OldPassword string `json:"old_password" binding:"required"`
			NewPassword string `json:"new_password" binding:"required,min=6"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			error(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		if err := authManager.ChangePassword(c.Request.Context(), sessionID, req.OldPassword, req.NewPassword); err != nil {
			error(c, http.StatusBadRequest, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleGetHostInfo 获取主机信息
func handleGetHostInfo(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		hostInfo, err := vboxConn.GetHostInfo(c.Request.Context())
		if err != nil {
			logger.Error("获取主机信息失败", zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, hostInfo)
	}
}

// handleListVMs 获取虚拟机列表
func handleListVMs(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		vms, err := vboxConn.GetMachines(c.Request.Context())
		if err != nil {
			logger.Error("获取虚拟机列表失败", zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, vms)
	}
}

// handleGetVM 获取虚拟机详情
func handleGetVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		vm, err := vboxConn.GetMachine(c.Request.Context(), id)
		if err != nil {
			logger.Error("获取虚拟机详情失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, vm)
	}
}

// handleCreateVM 创建虚拟机
func handleCreateVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var cfg types.VMConfig
		if err := c.ShouldBindJSON(&cfg); err != nil {
			error(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		vm, err := vboxConn.CreateMachine(c.Request.Context(), &cfg)
		if err != nil {
			logger.Error("创建虚拟机失败", zap.String("name", cfg.Name), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, vm)
	}
}

// handleUpdateVM 更新虚拟机配置
func handleUpdateVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var cfg types.VMConfig
		if err := c.ShouldBindJSON(&cfg); err != nil {
			error(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		// TODO: 实现更新逻辑
		logger.Info("更新虚拟机配置", zap.String("id", id))
		success(c, nil)
	}
}

// handleDeleteVM 删除虚拟机
func handleDeleteVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		removeFiles := c.DefaultQuery("removeFiles", "false") == "true"

		if err := vboxConn.DeleteMachine(c.Request.Context(), id, removeFiles); err != nil {
			logger.Error("删除虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleStartVM 启动虚拟机
func handleStartVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := vboxConn.StartMachine(c.Request.Context(), id); err != nil {
			logger.Error("启动虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleStopVM 停止虚拟机
func handleStopVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		force := c.DefaultQuery("force", "false") == "true"

		if err := vboxConn.StopMachine(c.Request.Context(), id, force); err != nil {
			logger.Error("停止虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleResetVM 重置虚拟机
func handleResetVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := vboxConn.StopMachine(c.Request.Context(), id, true); err != nil {
			logger.Error("重置虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}
		if err := vboxConn.StartMachine(c.Request.Context(), id); err != nil {
			logger.Error("重置虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handlePauseVM 暂停虚拟机
func handlePauseVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := vboxConn.PauseMachine(c.Request.Context(), id); err != nil {
			logger.Error("暂停虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleResumeVM 恢复虚拟机
func handleResumeVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := vboxConn.ResumeMachine(c.Request.Context(), id); err != nil {
			logger.Error("恢复虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleSaveVM 保存虚拟机状态
func handleSaveVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := vboxConn.StopMachine(c.Request.Context(), id, false); err != nil {
			logger.Error("保存虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleCloneVM 克隆虚拟机
func handleCloneVM(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req types.VMCloneRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			error(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		vm, err := vboxConn.CloneMachine(c.Request.Context(), id, &req)
		if err != nil {
			logger.Error("克隆虚拟机失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, vm)
	}
}

// handleListSnapshots 获取快照列表
func handleListSnapshots(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		snapshots, err := vboxConn.GetSnapshots(c.Request.Context(), id)
		if err != nil {
			logger.Error("获取快照列表失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, snapshots)
	}
}

// handleTakeSnapshot 创建快照
func handleTakeSnapshot(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req struct {
			Name        string `json:"name" binding:"required"`
			Description string `json:"description"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			error(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		snapshot, err := vboxConn.TakeSnapshot(c.Request.Context(), id, req.Name, req.Description)
		if err != nil {
			logger.Error("创建快照失败", zap.String("id", id), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, snapshot)
	}
}

// handleDeleteSnapshot 删除快照
func handleDeleteSnapshot(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		snapshotID := c.Param("snapshotId")

		if err := vboxConn.DeleteSnapshot(c.Request.Context(), id, snapshotID); err != nil {
			logger.Error("删除快照失败", zap.String("id", id), zap.String("snapshotId", snapshotID), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleRestoreSnapshot 恢复快照
func handleRestoreSnapshot(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		snapshotID := c.Param("snapshotId")

		if err := vboxConn.RestoreSnapshot(c.Request.Context(), id, snapshotID); err != nil {
			logger.Error("恢复快照失败", zap.String("id", id), zap.String("snapshotId", snapshotID), zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, nil)
	}
}

// handleGetOSTypes 获取操作系统类型列表
func handleGetOSTypes(vboxConn *vbox.Connector, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		osTypes, err := vboxConn.GetOSTypes(c.Request.Context())
		if err != nil {
			logger.Error("获取操作系统类型失败", zap.Error(err))
			error(c, http.StatusInternalServerError, err.Error())
			return
		}

		success(c, osTypes)
	}
}

// handleWebSocket 处理 WebSocket 连接已在 websocket.go 中实现
