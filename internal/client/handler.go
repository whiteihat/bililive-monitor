package client

// EventHandler 事件处理函数类型，接收原始字节数据。
type EventHandler func(data []byte)

// On 注册事件处理器。
// event: 事件名。
// handler: 事件处理函数。
func (c *Client) On(event string, handler EventHandler) {
	c.handlers[event] = handler
}
