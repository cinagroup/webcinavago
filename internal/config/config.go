package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	VBox     VBoxConfig     `mapstructure:"vbox"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Database DatabaseConfig `mapstructure:"database"`
	Log      LogConfig      `mapstructure:"log"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // debug, release, test
}

// VBoxConfig VirtualBox 配置
type VBoxConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	// 多服务器支持
	Servers []VBoxServerConfig `mapstructure:"servers"`
}

// VBoxServerConfig 单个 VirtualBox 服务器配置
type VBoxServerConfig struct {
	Name     string `mapstructure:"name"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	AuthMaster bool `mapstructure:"auth_master"` // 用于认证的主服务器
}

// AuthConfig 认证配置
type AuthConfig struct {
	Type           string `mapstructure:"type"` // builtin, ldap, ad, mysql
	SessionTimeout string `mapstructure:"session_timeout"`
	// LDAP/AD 配置
	LDAPHost     string `mapstructure:"ldap_host"`
	LDAPPort     int    `mapstructure:"ldap_port"`
	LDAPBase     string `mapstructure:"ldap_base"`
	LDAPBindDN   string `mapstructure:"ldap_bind_dn"`
	LDAPPassword string `mapstructure:"ldap_password"`
	// MySQL 配置
	MySQLDSN string `mapstructure:"mysql_dsn"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type     string `mapstructure:"type"` // sqlite, mysql, postgres
	DSN      string `mapstructure:"dsn"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Database string `mapstructure:"database"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"` // debug, info, warn, error
	File   string `mapstructure:"file"`
	MaxAge int    `mapstructure:"max_age"` // 日志保留天数
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: 8080,
			Mode: "release",
		},
		VBox: VBoxConfig{
			Host: "127.0.0.1",
			Port: 18083,
		},
		Auth: AuthConfig{
			Type:           "builtin",
			SessionTimeout: "24h",
		},
		Database: DatabaseConfig{
			Type: "sqlite",
			DSN:  "./data/vboxweb.db",
		},
		Log: LogConfig{
			Level:  "info",
			MaxAge: 30,
		},
	}
}

// Load 加载配置文件
func Load(path string) (*Config, error) {
	// 如果配置文件不存在，创建默认配置
	if _, err := os.Stat(path); os.IsNotExist(err) {
		cfg := DefaultConfig()
		if err := SaveDefaultConfig(path); err != nil {
			return nil, fmt.Errorf("创建默认配置文件失败：%w", err)
		}
		return cfg, nil
	}

	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败：%w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败：%w", err)
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// SaveDefaultConfig 保存默认配置到文件
func SaveDefaultConfig(path string) error {
	cfg := DefaultConfig()
	viper.SetDefault("server.port", cfg.Server.Port)
	viper.SetDefault("server.mode", cfg.Server.Mode)
	viper.SetDefault("vbox.host", cfg.VBox.Host)
	viper.SetDefault("vbox.port", cfg.VBox.Port)
	viper.SetDefault("auth.type", cfg.Auth.Type)
	viper.SetDefault("database.type", cfg.Database.Type)
	viper.SetDefault("database.dsn", cfg.Database.DSN)

	if err := os.MkdirAll("./data", 0755); err != nil {
		return err
	}

	return viper.SafeWriteConfigAs(path)
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("无效的服务器端口：%d", c.Server.Port)
	}

	if c.Server.Mode != "debug" && c.Server.Mode != "release" && c.Server.Mode != "test" {
		return fmt.Errorf("无效的服务器模式：%s", c.Server.Mode)
	}

	if c.VBox.Host == "" {
		return fmt.Errorf("VirtualBox 主机地址不能为空")
	}

	if c.VBox.Port < 1 || c.VBox.Port > 65535 {
		return fmt.Errorf("无效的 VirtualBox 端口：%d", c.VBox.Port)
	}

	return nil
}
