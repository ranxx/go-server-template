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
	"github.com/ranxx/go-server-template/pkg/utils"
)

// // Server 默认 TCP 服务器实现
// type Server struct {
// 	config            *ServerConfig
// 	connectionManager ConnectionManager
// 	messageHandler    MessageHandler
// 	listener          net.Listener
// 	running           bool
// 	runningMux        sync.RWMutex
// 	ctx               context.Context
// 	cancel            context.CancelFunc
// 	close             chan struct{}
// }

// Server TCP 服务器接口
type Server struct {
	opts              network.Options
	connectionManager network.ConnectionManager
	listener          net.Listener
	running           bool
	runningMux        sync.RWMutex
	ctx               context.Context
	cancel            context.CancelFunc
	close             chan struct{}
}

// NewServer 创建新的 TCP 服务器
func NewServer(opts ...network.Option) *Server {
	options := defaultOptions()
	for _, opt := range opts {
		opt(&options)
	}

	server := &Server{
		opts:              options,
		connectionManager: NewConnectionManager(options.MaxConnections),
		close:             make(chan struct{}),
	}

	return server
}

// // NewDefaultTCPServer 创建默认 TCP 服务器
// func NewDefaultTCPServer(config *ServerConfig) *Server {
// 	if config == nil {
// 		config = &ServerConfig{
// 			ListenAddr:      ":8080",
// 			MaxConnections:  10000,
// 			ReadBufferSize:  1024 * 4,
// 			WriteBufferSize: 1024 * 4,
// 			ReadTimeout:     30 * time.Second,
// 			WriteTimeout:    30 * time.Second,
// 			KeepAlive:       true,
// 			KeepAlivePeriod: 30 * time.Second,
// 		}
// 	}

// 	server := &Server{
// 		config:            config,
// 		connectionManager: NewDefaultConnectionManager(config.MaxConnections),
// 		close:             make(chan struct{}),
// 	}

// 	return server
// }

// SetMessageHandler 设置消息处理器
func (s *Server) SetMessageHandler(handler network.MessageHandler) {
	s.opts.Handler = handler
}

// GetConnectionManager 获取连接管理器
func (s *Server) GetConnectionManager() network.ConnectionManager {
	return s.connectionManager
}

// Start 启动服务器
func (s *Server) Start(ctx context.Context) error {
	s.runningMux.Lock()
	defer s.runningMux.Unlock()

	if s.running {
		return errors.NewErrCode(errors.ErrWSServerAlreadyRunning, "TCP 服务器已在运行")
	}

	// 创建监听器
	listener, err := net.Listen("tcp", s.opts.Address)
	if err != nil {
		return fmt.Errorf("TCP 监听失败: %w", err)
	}

	s.listener = listener
	s.running = true
	s.ctx, s.cancel = context.WithCancel(ctx)

	log.Logrus().Infof("TCP 服务器启动成功，监听地址: %s", s.opts.Address)

	// 启动接受连接的协程
	go s.acceptConnections()

	// 启动清理协程
	go s.cleanupRoutine()

	return nil
}

// Stop 停止服务器
func (s *Server) Stop(ctx context.Context) error {
	s.runningMux.Lock()
	defer s.runningMux.Unlock()

	if !s.running {
		return errors.NewErrCode(errors.ErrWSServerNotRunning, "TCP 服务器未运行")
	}

	s.running = false
	close(s.close)

	if s.cancel != nil {
		s.cancel()
	}

	// 关闭监听器
	if s.listener != nil {
		s.listener.Close()
	}

	// 关闭所有连接
	return s.connectionManager.Close()
}

// IsRunning 检查服务器是否运行中
func (s *Server) IsRunning() bool {
	s.runningMux.RLock()
	defer s.runningMux.RUnlock()
	return s.running
}

// acceptConnections 接受新连接
func (s *Server) acceptConnections() {
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			conn, err := s.listener.Accept()
			if err != nil {
				if s.IsRunning() {
					log.Logrus().Errorln("接受连接失败:", err)
				}
				continue
			}

			// 设置缓冲区大小
			// if tcpConn, ok := conn.(*net.TCPConn); ok {
			// 	if s.config.ReadBufferSize > 0 {
			// 		tcpConn.SetReadBuffer(s.config.ReadBufferSize)
			// 	}
			// 	if s.config.WriteBufferSize > 0 {
			// 		tcpConn.SetWriteBuffer(s.config.WriteBufferSize)
			// 	}
			// }

			// 处理新连接
			go s.handleNewConnection(conn)
		}
	}
}

// handleNewConnection 处理新连接
func (s *Server) handleNewConnection(conn net.Conn) {
	// 生成临时连接ID（使用远程地址）
	remoteAddr := conn.RemoteAddr().String()

	// 创建连接实例
	tcpConn := NewConnection(s.ctx, remoteAddr, conn, s.close, nil, func(o *network.Options) {
		*o = s.opts
	})

	// 添加到连接管理器
	if err := s.connectionManager.AddConnection(tcpConn); err != nil {
		conn.Close()
		log.Logrus().Errorln("添加连接失败:", err)
		return
	}

	// 调用连接建立回调
	if s.opts.Handler != nil {
		if err := s.opts.Handler.OnConnect(s.ctx, tcpConn); err != nil {
			s.connectionManager.RemoveConnection(remoteAddr)
			conn.Close()
			log.Logrus().Errorln("连接建立回调失败:", err)
			return
		}
	}

	// 启动消息读取协程
	s.handleConnection(tcpConn)
}

// handleConnection 处理单个连接的消息
func (s *Server) handleConnection(tcpConn *Connection) {
	defer func() {
		s.connectionManager.RemoveConnection(tcpConn.GetID())
		if s.opts.Handler != nil {
			s.opts.Handler.OnDisconnect(s.ctx, tcpConn, nil)
		}
		tcpConn.Close()
		log.Logrus().Infoln("TCP 连接已关闭, ID:", tcpConn.GetID())
		if err := recover(); err != nil {
			log.Logrus().Errorln("连接处理协程发生恐慌:", err)
			log.Logrus().Errorln(utils.CurrentGStack())
		}
	}()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-tcpConn.close:
			return
		default:
			// 读取消息
			data, err := tcpConn.readMessage()
			if err != nil {
				if err == io.EOF {
					log.Logrus().Infof("客户端 %s 主动断开连接", tcpConn.GetID())
					return
				}

				// 网络错误处理
				if netErr, ok := err.(net.Error); ok {
					if netErr.Timeout() {
						// 超时错误，继续读取
						log.Logrus().Warnf("客户端 %s 读取超时，继续等待: %v", tcpConn.GetID(), err)
						if s.opts.Handler != nil {
							s.opts.Handler.OnError(s.ctx, tcpConn, err)
						}
						continue
					} else {
						// 其他网络错误，退出
						log.Logrus().Errorf("客户端 %s 网络错误: %v", tcpConn.GetID(), err)
						return
					}
				}

				// 其他错误，继续读取
				if s.opts.Handler != nil {
					s.opts.Handler.OnError(s.ctx, tcpConn, err)
				}
				log.Logrus().Errorf("客户端 %s 读取消息出现错误，继续读取: %v", tcpConn.GetID(), err)
				continue
			}

			// 解码消息
			var message interface{}
			if s.opts.Coder != nil {
				msg, err := s.opts.Coder.Unmarshal(data)
				if err != nil {
					if s.opts.Handler != nil {
						s.opts.Handler.OnError(s.ctx, tcpConn, err)
					}
					log.Logrus().Errorf("客户端 %s 消息解码失败: %v", tcpConn.GetID(), err)
					continue
				}
				message = msg
			} else {
				message = data
			}

			// 调用消息处理回调
			if s.opts.Handler != nil {
				if err := s.opts.Handler.OnMessage(s.ctx, tcpConn, message); err != nil {
					s.opts.Handler.OnError(s.ctx, tcpConn, err)
				}
			}
		}
	}
}

// cleanupRoutine 清理断开的连接
func (s *Server) cleanupRoutine() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.close:
			return
		case <-ticker.C:
			s.cleanupClosedConnections()
		}
	}
}

// cleanupClosedConnections 清理已关闭的连接
func (s *Server) cleanupClosedConnections() {
	connections := s.connectionManager.GetConnections()
	for _, conn := range connections {
		if conn.IsClosed() {
			s.connectionManager.RemoveConnection(conn.GetID())
		}
	}
}
