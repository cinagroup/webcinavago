package auth

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/go-virtualbox-web/internal/config"
	"github.com/go-virtualbox-web/internal/types"
)

// User 用户信息
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"` // 不序列化
	Admin     bool      `json:"admin"`
	CreatedAt time.Time `json:"created_at"`
	LastLogin time.Time `json:"last_login"`
}

// Session 用户会话
type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Admin     bool      `json:"admin"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Manager 认证管理器
type Manager struct {
	cfg    *config.AuthConfig
	logger *zap.Logger
	auth   AuthProvider
	sessions map[string]*Session
	mu      sync.RWMutex
}

// AuthProvider 认证提供者接口
type AuthProvider interface {
	Login(ctx context.Context, username, password string) (*User, error)
	ChangePassword(ctx context.Context, userID, oldPass, newPass string) error
	GetUser(ctx context.Context, userID string) (*User, error)
	ListUsers(ctx context.Context) ([]*User, error)
	CreateUser(ctx context.Context, user *User, password string) error
	DeleteUser(ctx context.Context, userID string) error
	Close() error
}

// NewManager 创建认证管理器
func NewManager(cfg *config.AuthConfig, logger *zap.Logger) (*Manager, error) {
	var auth AuthProvider
	var err error

	switch cfg.Type {
	case "builtin":
		auth, err = NewBuiltinAuth(cfg, logger)
	case "ldap":
		auth, err = NewLDAPAuth(cfg, logger)
	case "ad":
		auth, err = NewADAuth(cfg, logger)
	case "mysql":
		auth, err = NewMySQLAuth(cfg, logger)
	default:
		return nil, fmt.Errorf("未知的认证类型：%s", cfg.Type)
	}

	if err != nil {
		return nil, err
	}

	m := &Manager{
		cfg:      cfg,
		logger:   logger,
		auth:     auth,
		sessions: make(map[string]*Session),
	}

	// 启动会话清理 goroutine
	go m.cleanupSessions()

	return m, nil
}

// Login 用户登录
func (m *Manager) Login(ctx context.Context, username, password string) (*Session, error) {
	user, err := m.auth.Login(ctx, username, password)
	if err != nil {
		m.logger.Warn("登录失败", zap.String("username", username), zap.Error(err))
		return nil, fmt.Errorf("用户名或密码错误")
	}

	sessionTimeout, err := time.ParseDuration(m.cfg.SessionTimeout)
	if err != nil {
		sessionTimeout = 24 * time.Hour
	}

	session := &Session{
		ID:        generateSessionID(),
		UserID:    user.ID,
		Username:  user.Username,
		Admin:     user.Admin,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(sessionTimeout),
	}

	m.mu.Lock()
	m.sessions[session.ID] = session
	m.mu.Unlock()

	m.logger.Info("用户登录成功", zap.String("username", username))
	return session, nil
}

// Logout 用户登出
func (m *Manager) Logout(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.sessions, sessionID)
	return nil
}

// ValidateSession 验证会话
func (m *Manager) ValidateSession(sessionID string) (*Session, error) {
	m.mu.RLock()
	session, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("会话不存在")
	}

	if time.Now().After(session.ExpiresAt) {
		m.mu.Lock()
		delete(m.sessions, sessionID)
		m.mu.Unlock()
		return nil, fmt.Errorf("会话已过期")
	}

	return session, nil
}

// ChangePassword 修改密码
func (m *Manager) ChangePassword(ctx context.Context, sessionID, oldPass, newPass string) error {
	session, err := m.ValidateSession(sessionID)
	if err != nil {
		return err
	}

	return m.auth.ChangePassword(ctx, session.UserID, oldPass, newPass)
}

// GetUser 获取当前用户信息
func (m *Manager) GetUser(ctx context.Context, sessionID string) (*User, error) {
	session, err := m.ValidateSession(sessionID)
	if err != nil {
		return nil, err
	}

	return m.auth.GetUser(ctx, session.UserID)
}

// cleanupSessions 定期清理过期会话
func (m *Manager) cleanupSessions() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for id, session := range m.sessions {
			if now.After(session.ExpiresAt) {
				delete(m.sessions, id)
			}
		}
		m.mu.Unlock()
	}
}

// Close 关闭认证管理器
func (m *Manager) Close() error {
	return m.auth.Close()
}

// generateSessionID 生成会话 ID
func generateSessionID() string {
	// TODO: 使用更安全的随机数生成
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}

// HashPassword 密码哈希
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
