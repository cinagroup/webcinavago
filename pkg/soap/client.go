package soap

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Client SOAP 客户端
type Client struct {
	endpoint string
	username string
	password string
	client   *http.Client
	session  string
}

// NewClient 创建 SOAP 客户端
func NewClient(endpoint, username, password string) *Client {
	return &Client{
		endpoint: endpoint,
		username: username,
		password: password,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetSession 设置会话
func (c *Client) SetSession(session string) {
	c.session = session
}

// GetSession 获取会话
func (c *Client) GetSession() string {
	return c.session
}
