package auth

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/go-virtualbox-web/internal/config"
)

// BuiltinAuth 内置认证提供者
type BuiltinAuth struct {
	cfg    *config.AuthConfig
	logger *zap.Logger
	db     *gorm.DB
	mu     sync.RWMutex
}

// UserDB 数据库用户模型
type UserDB struct {
	ID        uint      `gorm:"primaryKey"`
	UUID      string    `gorm:"uniqueIndex;size:36"`
	Username  string    `gorm:"uniqueIndex;size:64"`
	Password  string    `gorm:"size:255"`
	Admin     bool      `gorm:"default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
	LastLogin *time.Time
}

// NewBuiltinAuth 创建内置认证
func NewBuiltinAuth(cfg *config.AuthConfig, logger *zap.Logger) (*BuiltinAuth, error) {
	// 确保数据目录存在
	dataDir := "./data"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败：%w", err)
	}

	dbPath := filepath.Join(dataDir, "users.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败：%w", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(&UserDB{}); err != nil {
		return nil, fmt.Errorf("数据库迁移失败：%w", err)
	}

	auth := &BuiltinAuth{
		cfg:    cfg,
		logger: logger,
		db:     db,
	}

	// 初始化默认管理员账号
	if err := auth.initDefaultAdmin(); err != nil {
		logger.Error("初始化默认管理员失败", zap.Error(err))
	}

	return auth, nil
}

// initDefaultAdmin 初始化默认管理员
func (a *BuiltinAuth) initDefaultAdmin() error {
	var count int64
	if err := a.db.Model(&UserDB{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return nil // 已有用户，不创建
	}

	hashedPwd, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := UserDB{
		UUID:     "admin-0000-0000-0000-000000000000",
		Username: "admin",
		Password: string(hashedPwd),
		Admin:    true,
	}

	return a.db.Create(&user).Error
}

// Login 用户登录
func (a *BuiltinAuth) Login(ctx context.Context, username, password string) (*User, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var userDB UserDB
	if err := a.db.Where("username = ?", username).First(&userDB).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userDB.Password), []byte(password)); err != nil {
		return nil, fmt.Errorf("密码错误")
	}

	// 更新最后登录时间
	now := time.Now()
	a.db.Model(&userDB).Update("last_login", now)

	return &User{
		ID:        userDB.UUID,
		Username:  userDB.Username,
		Admin:     userDB.Admin,
		CreatedAt: userDB.CreatedAt,
		LastLogin: now,
	}, nil
}

// ChangePassword 修改密码
func (a *BuiltinAuth) ChangePassword(ctx context.Context, userID, oldPass, newPass string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	var userDB UserDB
	if err := a.db.Where("uuid = ?", userID).First(&userDB).Error; err != nil {
		return fmt.Errorf("用户不存在")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userDB.Password), []byte(oldPass)); err != nil {
		return fmt.Errorf("原密码错误")
	}

	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return a.db.Model(&userDB).Update("password", string(hashedPwd)).Error
}

// GetUser 获取用户信息
func (a *BuiltinAuth) GetUser(ctx context.Context, userID string) (*User, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var userDB UserDB
	if err := a.db.Where("uuid = ?", userID).First(&userDB).Error; err != nil {
		return nil, err
	}

	return &User{
		ID:        userDB.UUID,
		Username:  userDB.Username,
		Admin:     userDB.Admin,
		CreatedAt: userDB.CreatedAt,
		LastLogin: userDB.LastLogin,
	}, nil
}

// ListUsers 获取用户列表
func (a *BuiltinAuth) ListUsers(ctx context.Context) ([]*User, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var users []UserDB
	if err := a.db.Find(&users).Error; err != nil {
		return nil, err
	}

	result := make([]*User, 0, len(users))
	for _, u := range users {
		result = append(result, &User{
			ID:        u.UUID,
			Username:  u.Username,
			Admin:     u.Admin,
			CreatedAt: u.CreatedAt,
			LastLogin: u.LastLogin,
		})
	}

	return result, nil
}

// CreateUser 创建用户
func (a *BuiltinAuth) CreateUser(ctx context.Context, user *User, password string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userDB := UserDB{
		UUID:     generateUUID(),
		Username: user.Username,
		Password: string(hashedPwd),
		Admin:    user.Admin,
	}

	return a.db.Create(&userDB).Error
}

// DeleteUser 删除用户
func (a *BuiltinAuth) DeleteUser(ctx context.Context, userID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// 不允许删除最后一个管理员
	var adminCount int64
	a.db.Model(&UserDB{}).Where("admin = ?", true).Count(&adminCount)
	
	if adminCount <= 1 {
		var userDB UserDB
		if err := a.db.Where("uuid = ?", userID).First(&userDB).Error; err == nil {
			if userDB.Admin {
				return fmt.Errorf("不能删除最后一个管理员用户")
			}
		}
	}

	return a.db.Where("uuid = ?", userID).Delete(&UserDB{}).Error
}

// Close 关闭
func (a *BuiltinAuth) Close() error {
	sqlDB, err := a.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// generateUUID 生成 UUID
func generateUUID() string {
	// TODO: 使用更安全的 UUID 生成
	return fmt.Sprintf("user-%d", time.Now().UnixNano())
}
