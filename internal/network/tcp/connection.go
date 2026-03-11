package tcp

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/network"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Connection TCP 连接的具体实现
type Connection struct {
	id          string
	conn        net.Conn
	closed      bool
	closedMux   sync.RWMutex
	connectedAt time.Time
	sendChan    chan *[]byte
	close       chan struct{}
	metadata    map[any]any
	metadataMux sync.RWMutex
	// pack        Packer
	opts network.Options
	// cfg *ServerConfig
}

// NewConnection 创建新的 TCP 连接
func NewConnection(ctx context.Context, id string, conn net.Conn, close chan struct{}, metadata map[any]any, opts ...network.Option) *Connection {
	options := network.Options{}
	for _, opt := range opts {
		opt(&options)
	}

	if metadata == nil {
		metadata = make(map[any]any)
	}

	if close == nil {
		close = make(chan struct{})
	}

	tcpConn := &Connection{
		id:          id,
		conn:        conn,
		metadata:    metadata,
		connectedAt: time.Now(),
		sendChan:    make(chan *[]byte, 1024),
		close:       close,
		// cfg:         cfg,
		// pack:        pack.Default(),
		opts: options,
	}

	if tcpConn, ok := conn.(*net.TCPConn); ok {
		tcpConn.SetKeepAlive(true)
	}

	// 启动发送协程
	go tcpConn.writePump()

	return tcpConn
}

// GetID 获取连接唯一标识
func (c *Connection) GetID() string {
	return c.id
}

// SetID 设置连接唯一标识
func (c *Connection) SetID(id string) {
	c.id = id
}

// GetMetadata 获取连接元数据
func (c *Connection) GetMetadata(key any) (any, bool) {
	c.metadataMux.RLock()
	defer c.metadataMux.RUnlock()

	val, ok := c.metadata[key]
	if !ok {
		return nil, false
	}

	return val, true
}

// SetMetadata 设置连接元数据
func (c *Connection) SetMetadata(key, value any) {
	c.metadataMux.Lock()
	defer c.metadataMux.Unlock()
	c.metadata[key] = value
}

// GetMetadatas 获取所有连接元数据
func (c *Connection) GetMetadatas() map[any]any {
	c.metadataMux.RLock()
	defer c.metadataMux.RUnlock()

	result := make(map[any]any)
	for k, v := range c.metadata {
		result[k] = v
	}
	return result
}

// Send 发送消息
func (c *Connection) Send(_data any) error {
	if c.IsClosed() {
		return errors.NewErrCode(errors.ErrWSConnectionClosed, "连接已关闭")
	}

	var err error
	var data []byte

	switch v := _data.(type) {
	case []byte:
		data = v
	default:
		if c.opts.Coder == nil {
			return errors.NewErrCode(errors.ErrBadRequest, "消息编码器未配置")
		}
		data, err = c.opts.Coder.Marshal(_data)
		if err != nil {
			return err
		}
	}

	// 打包消息
	data, err = c.opts.Packer.Pack(data)
	if err != nil {
		return err
	}

	// 发送消息
	select {
	case c.sendChan <- &data:
		return nil
	case <-c.close:
		return errors.NewErrCode(errors.ErrWSConnectionClosed, "连接已关闭")
	default:
		return errors.NewErrCode(errors.ErrBadRequest, "发送队列已满")
	}
}

// Close 关闭连接
func (c *Connection) Close() error {
	c.closedMux.Lock()
	defer c.closedMux.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true
	// close(c.close)
	return c.conn.Close()
}

// IsClosed 检查连接是否已关闭
func (c *Connection) IsClosed() bool {
	c.closedMux.RLock()
	defer c.closedMux.RUnlock()
	return c.closed
}

// GetRemoteAddr 获取远程地址
func (c *Connection) GetRemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

// GetConnectedAt 获取连接时间
func (c *Connection) GetConnectedAt() time.Time {
	return c.connectedAt
}

// writePump 发送消息的协程
func (c *Connection) writePump() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	defer c.Close()

	for {
		select {
		case message, ok := <-c.sendChan:
			if !ok {
				return
			}

			// 写入消息体
			if _, err := c.conn.Write(*message); err != nil {
				log.Logrus().Errorln("TCP uid:", c.GetID(), "发送消息失败:", err)
				return
			}
			// log.Logrus().Printf("TCP uid:%s 发送消息成功，长度: %d bytes", c.GetID(), len(*message))

		case <-ticker.C:
			// 定期检查连接状态
		case <-c.close:
			return
		}
	}
}

// readMessage 读取一条完整消息
func (c *Connection) readMessage() ([]byte, error) {
	// 读取消息长度（4字节）
	lengthBuf := make([]byte, c.opts.Packer.GetHeadLength())
	if _, err := io.ReadFull(c.conn, lengthBuf); err != nil {
		return nil, err
	}

	length, err := c.opts.Packer.UnpackHead(lengthBuf)
	if err != nil {
		return nil, err
	}

	// 防止过大的消息
	maxMessageSize := uint32(1024 * 1024 * 10) // 10MB
	if length > maxMessageSize {
		return nil, errors.NewErrCode(errors.ErrBadRequest, fmt.Sprintf("消息过大 %d bytes", length))
	}

	// 读取消息体
	messageBuf := make([]byte, length)
	if _, err := io.ReadFull(c.conn, messageBuf); err != nil {
		return nil, err
	}

	return messageBuf, nil
}
