// Package client 提供与 B 站直播弹幕服务器的 WebSocket 客户端实现。
package client

import (
	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
)

// Option 客户端配置选项函数类型。
type Option func(*Client)

// WithHost 设置 WebSocket 服务器地址。
func WithHost(host string) Option {
	return func(c *Client) {
		c.host = host
	}
}

// WithCookie 设置登录 Cookie。
func WithCookie(cookie string) Option {
	return func(c *Client) {
		c.cookie = cookie
	}
}

// Client 表示与 B 站直播弹幕服务器的 WebSocket 客户端。
type Client struct {
	conn     *websocket.Conn         // WebSocket 连接对象
	roomID   string                  // 直播间 ID
	cookie   string                  // 登录 Cookie（可选）
	host     string                  // 服务器地址（WebSocket URL）
	handlers map[string]EventHandler // 事件处理器映射，key 为事件名
}

// NewClient 创建一个新的 Client 实例。
// roomID: 直播间 ID。
// opts: 可选配置项，如 WithHost、WithCookie 等。
func NewClient(roomID string, opts ...Option) *Client {
	c := &Client{
		roomID:   roomID,
		handlers: make(map[string]EventHandler),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// Start 启动客户端，建立 WebSocket 连接。
func (c *Client) Start() error {
	if err := c.connect(); err != nil {
		return err
	}

	return nil
}

// Stop 关闭 WebSocket 连接。
func (c *Client) Stop() error {
	return c.conn.Close()
}

// connect 建立与服务器的 WebSocket 连接。
func (c *Client) connect() error {
	if c.host == "" {
		// TODO: 根据 roomID 做http请求获取正确的 host
		c.host = "wss://broadcastlv.chat.bilibili.com:2245/sub"
	}

	conn, _, err := websocket.DefaultDialer.Dial(c.host, nil)
	if err != nil {
		log.Errorf("connect dial failed: %v", err)
		return err
	}

	c.conn = conn
	return nil
}
