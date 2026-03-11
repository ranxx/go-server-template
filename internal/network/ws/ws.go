package ws

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// Connection 表示一个 WebSocket 连接
type Connection interface {
	// GetID 获取连接唯一标识
	GetID() string
	// SetID 设置连接唯一标识
	SetID(id string)
	// GetMetadata 获取连接元数据
	GetMetadata(key any) (any, bool)
	// GetMetadatas 获取连接元数据
	GetMetadatas() map[any]any
	// SetMetadata 设置连接元数据
	SetMetadata(key any, value any)
	// Send 发送消息
	Send(data any) error
	// Close 关闭连接
	Close() error
	// IsClosed 检查连接是否已关闭
	IsClosed() bool
	// GetRemoteAddr 获取远程地址
	GetRemoteAddr() net.Addr
	// GetConnectedAt 获取连接时间
	GetConnectedAt() time.Time
}

// MessageHandler 消息处理器接口
type MessageHandler interface {
	// OnConnect 连接建立时的回调
	OnConnect(ctx context.Context, conn Connection) error
	// OnMessage 收到消息时的回调
	OnMessage(ctx context.Context, conn Connection, val any) error
	// OnDisconnect 连接断开时的回调
	OnDisconnect(ctx context.Context, conn Connection, err error)
	// OnError 发生错误时的回调
	OnError(ctx context.Context, conn Connection, err error)
}

// ConnectionManager 连接管理器接口
type ConnectionManager interface {
	// AddConnection 添加连接
	AddConnection(conn Connection) error
	// AuthenticateConnection 认证连接
	AuthenticateConnection(conn Connection) error
	// RemoveConnection 移除连接
	RemoveConnection(id string) error
	// GetConnection 根据ID获取连接
	GetConnection(ids string) (Connection, bool)
	// GetAllConnections 获取所有连接
	GetConnections(ids ...string) []Connection
	// Broadcast 广播消息给所有连接
	Broadcast(val any, ids ...string)
	// GetConnectionCount 获取连接数量
	GetConnectionCount() int
	// Close 关闭所有连接
	Close() error
}

// WebSocketServer WebSocket 服务器接口
type WebSocketServer interface {
	// SetMessageHandler 设置消息处理器
	SetMessageHandler(handler MessageHandler)
	// GetConnectionManager 获取连接管理器
	GetConnectionManager() ConnectionManager
	// HandleWebSocket 处理 WebSocket 升级和连接
	HandleWebSocket(r *http.Request, w http.ResponseWriter, userID string, metadata map[any]any) error
	// Start 启动服务器
	Start(ctx context.Context) error
	// Stop 停止服务器
	Stop(ctx context.Context) error
	// IsRunning 检查服务器是否运行中
	IsRunning() bool
}

// Coder 编码器接口
type Coder interface {
	Unmarshal(data []byte) (interface{}, error)

	Marshal(v interface{}) ([]byte, error)
}

// ServerConfig 服务器配置
type ServerConfig struct {
	MaxConnections   int
	ReadBufferSize   int
	WriteBufferSize  int
	HandshakeTimeout time.Duration
	CheckOrigin      func(r interface{}) bool
	Upgrader         *websocket.Upgrader
	Coder            Coder
}
