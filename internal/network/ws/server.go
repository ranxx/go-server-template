package ws

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// DefaultWebSocketServer 默认 WebSocket 服务器实现
type DefaultWebSocketServer struct {
	config            *ServerConfig
	connectionManager ConnectionManager
	messageHandler    MessageHandler
	upgrader          *websocket.Upgrader
	running           bool
	runningMux        sync.RWMutex
	ctx               context.Context
	cancel            context.CancelFunc
	sendChan          chan []byte
	close             chan struct{}
}

// NewDefaultWebSocketServer 创建默认 WebSocket 服务器
func NewDefaultWebSocketServer(config *ServerConfig) *DefaultWebSocketServer {
	if config == nil {
		config = &ServerConfig{
			MaxConnections:   10000,
			ReadBufferSize:   1024,
			WriteBufferSize:  1024,
			HandshakeTimeout: 10 * time.Second,
		}
	}

	// 设置默认的 Upgrader
	if config.Upgrader == nil {
		config.Upgrader = &websocket.Upgrader{
			ReadBufferSize:   config.ReadBufferSize,
			WriteBufferSize:  config.WriteBufferSize,
			HandshakeTimeout: config.HandshakeTimeout,
			CheckOrigin: func(r *http.Request) bool {
				if config.CheckOrigin != nil {
					return config.CheckOrigin(r)
				}
				return true // 默认允许所有来源
			},
		}
	}

	server := &DefaultWebSocketServer{
		config:            config,
		connectionManager: NewDefaultConnectionManager(config.MaxConnections),
		upgrader:          config.Upgrader,
	}

	return server
}

// SetMessageHandler 设置消息处理器
func (s *DefaultWebSocketServer) SetMessageHandler(handler MessageHandler) {
	s.messageHandler = handler
}

// GetConnectionManager 获取连接管理器
func (s *DefaultWebSocketServer) GetConnectionManager() ConnectionManager {
	return s.connectionManager
}

// HandleWebSocket 处理 WebSocket 升级和连接（Gin版本）
func (s *DefaultWebSocketServer) HandleWebSocket(r *http.Request, w http.ResponseWriter, uid string, metadata map[any]any) error {
	// 类型断言，支持 Gin 和标准 HTTP
	// var writer http.ResponseWriter
	// var request *http.Request

	// switch wt := w.(type) {
	// case *gin.Context:
	// 	writer = wt.Writer
	// 	request = wt.Request
	// case http.ResponseWriter:
	// 	writer = wt
	// 	if req, ok := r.(*http.Request); ok {
	// 		request = req
	// 	} else {
	// 		return errors.NewErrCode(errors.ErrWSInvalidUpgrade, "无效的 WebSocket 升级请求")
	// 	}
	// default:
	// 	return errors.NewErrCode(errors.ErrWSInvalidUpgrade, "无效的 WebSocket 升级请求")
	// }

	// 升级到 WebSocket
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Logrus().Errorln("WebSocket 升级失败:", err)
		return fmt.Errorf("websocket upgrade failed: %w", err)
	}

	// 生成连接ID
	// connID := s.generateConnectionID(conn.RemoteAddr().String())

	// 创建连接实例
	wsConn := NewWebSocketConnection(s.ctx, uid, conn, s.close, metadata)
	wsConn.cfg = s.config

	// 添加到连接管理器
	if err := s.connectionManager.AddConnection(wsConn); err != nil {
		conn.Close()
		log.Logrus().Errorln("添加连接失败:", err)
		return err
	}

	// 调用连接建立回调
	if s.messageHandler != nil {
		if err := s.messageHandler.OnConnect(s.ctx, wsConn); err != nil {
			s.connectionManager.RemoveConnection(uid)
			conn.Close()
			log.Logrus().Errorln("连接建立回调失败:", err)
			return err
		}
	}

	// 启动消息读取协程
	go s.handleConnection(wsConn)

	return nil
}

// Start 启动服务器
func (s *DefaultWebSocketServer) Start(ctx context.Context) error {
	s.runningMux.Lock()
	defer s.runningMux.Unlock()

	if s.running {
		return errors.NewErrCode(errors.ErrWSServerAlreadyRunning, "WebSocket 服务器已在运行")
	}

	s.running = true
	s.ctx = ctx
	return nil
}

// Stop 停止服务器
func (s *DefaultWebSocketServer) Stop(ctx context.Context) error {
	s.runningMux.Lock()
	defer s.runningMux.Unlock()

	if !s.running {
		return errors.NewErrCode(errors.ErrWSServerNotRunning, "WebSocket 服务器未运行")
	}

	s.running = false
	if s.cancel != nil {
		s.cancel()
	}

	// 关闭所有连接
	return s.connectionManager.Close()
}

// IsRunning 检查服务器是否运行中
func (s *DefaultWebSocketServer) IsRunning() bool {
	s.runningMux.RLock()
	defer s.runningMux.RUnlock()
	return s.running
}

// handleConnection 处理单个连接的消息
func (s *DefaultWebSocketServer) handleConnection(wsConn *WebSocketConnection) {
	defer func() {
		s.connectionManager.RemoveConnection(wsConn.GetID())
		if s.messageHandler != nil {
			s.messageHandler.OnDisconnect(s.ctx, wsConn, nil)
		}
		wsConn.Close()
		log.Logrus().Errorln("连接已关闭, ID:", wsConn.GetID())
		if err := recover(); err != nil {
			log.Logrus().Errorln("连接处理协程发生恐慌:", err)
			log.Logrus().Errorln(utils.CurrentGStack())
		}
	}()
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			messageType, data, err := wsConn.conn.ReadMessage()
			if err != nil {
				// 只有对方主动断开连接时才退出
				// CloseNormalClosure(1000): 客户端正常关闭连接
				// CloseGoingAway(1001): 客户端离开（如关闭浏览器标签页）
				// CloseAbnormalClosure(1006): 网络异常断开
				if websocket.IsCloseError(err,
					websocket.CloseNormalClosure,
					websocket.CloseGoingAway,
					websocket.CloseAbnormalClosure,
				) {
					log.Logrus().Errorf("客户端 %s 主动断开连接: %v", wsConn.GetID(), err)
					return
				}

				// 网络连接已关闭相关错误，需要退出
				errStr := err.Error()
				if strings.Contains(errStr, "use of closed network connection") ||
					strings.Contains(errStr, "connection reset by peer") ||
					strings.Contains(errStr, "broken pipe") {
					log.Logrus().Errorf("客户端 %s 网络连接断开: %v", wsConn.GetID(), err)
					return
				}

				// 其他所有错误都继续读取，包括但不限于：
				// - CloseProtocolError(1002): 协议错误
				// - CloseNoStatusReceived(1005): 未收到状态码
				// - 网络 I/O 错误、超时等
				if s.messageHandler != nil {
					// s.messageHandler.OnError(s.ctx, wsConn, err)
				}
				log.Logrus().Errorf("客户端 %s 读取消息出现错误，继续读取: %v", wsConn.GetID(), err)
				continue
			}

			_ = messageType

			// 调用消息处理回调
			if s.messageHandler != nil {

				if err := s.messageHandler.OnMessage(s.ctx, wsConn, data); err != nil {
					s.messageHandler.OnError(s.ctx, wsConn, err)
				}
			}
		}
	}
}

// cleanupRoutine 清理断开的连接
func (s *DefaultWebSocketServer) cleanupRoutine() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.cleanupClosedConnections()
		}
	}
}

// cleanupClosedConnections 清理已关闭的连接
func (s *DefaultWebSocketServer) cleanupClosedConnections() {
	connections := s.connectionManager.GetConnections()
	for _, conn := range connections {
		if conn.IsClosed() {
			s.connectionManager.RemoveConnection(conn.GetID())
		}
	}
}
