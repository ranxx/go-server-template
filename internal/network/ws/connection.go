package ws

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/pkg/log"
)

// WebSocketConnection WebSocket 连接的具体实现
type WebSocketConnection struct {
	id          string
	conn        *websocket.Conn
	closed      bool
	closedMux   sync.RWMutex
	connectedAt time.Time
	sendChan    chan *[]byte
	close       chan struct{}
	metadata    map[any]any
	metadataMux sync.RWMutex

	cfg *ServerConfig
}

// NewWebSocketConnection 创建新的 WebSocket 连接
func NewWebSocketConnection(ctx context.Context, id string, conn *websocket.Conn, close chan struct{}, metadata map[any]any) *WebSocketConnection {
	if metadata == nil {
		metadata = make(map[any]any)
	}

	if close == nil {
		close = make(chan struct{})
	}

	wsConn := &WebSocketConnection{
		id:          id,
		conn:        conn,
		metadata:    metadata,
		connectedAt: time.Now(),
		sendChan:    make(chan *[]byte, 1024),
		close:       close,
	}

	// 启动发送协程
	go wsConn.writePump()

	return wsConn
}

// GetID 获取连接唯一标识
func (c *WebSocketConnection) GetID() string {
	return c.id
}

// SetID 设置连接唯一标识
func (c *WebSocketConnection) SetID(id string) {
	c.id = id
}

// GetMetadata 获取连接元数据
func (c *WebSocketConnection) GetMetadata(key any) (any, bool) {
	c.metadataMux.RLock()
	defer c.metadataMux.RUnlock()

	val, ok := c.metadata[key]
	if !ok {
		return nil, false
	}

	return val, true
}

// SetMetadata 设置连接元数据
func (c *WebSocketConnection) SetMetadata(key, value any) {
	c.metadataMux.Lock()
	defer c.metadataMux.Unlock()
	c.metadata[key] = value
}

// GetMetadatas 获取所有连接元数据
func (c *WebSocketConnection) GetMetadatas() map[any]any {
	c.metadataMux.RLock()
	defer c.metadataMux.RUnlock()

	result := make(map[any]any)
	for k, v := range c.metadata {
		result[k] = v
	}
	return result
}

// Send 发送消息
func (c *WebSocketConnection) Send(_data any) error {
	if c.IsClosed() {
		return errors.NewErrCode(errors.ErrWSConnectionClosed, "连接已关闭")
	}

	var err error
	var data []byte

	switch v := _data.(type) {
	case []byte:
		data = v
	default:
		if c.cfg == nil || c.cfg.Coder == nil {
			return errors.NewErrCode(errors.ErrBadRequest, "消息编码器未配置")
		}
		data, err = c.cfg.Coder.Marshal(_data)
		if err != nil {
			return err
		}
	}
	c.sendChan <- &data
	return nil
}

// Close 关闭连接
func (c *WebSocketConnection) Close() error {
	c.closedMux.Lock()
	defer c.closedMux.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true
	close(c.close)
	return c.conn.Close()
}

// IsClosed 检查连接是否已关闭
func (c *WebSocketConnection) IsClosed() bool {
	c.closedMux.RLock()
	defer c.closedMux.RUnlock()
	return c.closed
}

// GetRemoteAddr 获取远程地址
func (c *WebSocketConnection) GetRemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

// GetConnectedAt 获取连接时间
func (c *WebSocketConnection) GetConnectedAt() time.Time {
	return c.connectedAt
}

// writePump 发送消息的协程
func (c *WebSocketConnection) writePump() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	defer c.Close()

	for {
		select {
		case message, ok := <-c.sendChan:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.BinaryMessage, *message); err != nil {
				log.Logrus().Errorln("WebSocket uid:", c.GetID(), "发送消息失败:", err)
				return
			}
		case <-ticker.C:
		case <-c.close:
			return
		}
	}
}
