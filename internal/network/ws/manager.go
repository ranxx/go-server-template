package ws

import (
	"sync"

	"github.com/ranxx/go-server-template/internal/errors"
)

// DefaultConnectionManager 默认连接管理器实现
type DefaultConnectionManager struct {
	unauthedConnections map[string]Connection // Connection.GetRemoteAddr().String() 作为 key
	connections         map[string]Connection
	mutex               sync.RWMutex
	maxConnections      int
}

// NewDefaultConnectionManager 创建默认连接管理器
func NewDefaultConnectionManager(maxConnections int) *DefaultConnectionManager {
	if maxConnections <= 0 {
		maxConnections = 10000 // 默认最大连接数
	}

	return &DefaultConnectionManager{
		unauthedConnections: make(map[string]Connection),
		connections:         make(map[string]Connection),
		maxConnections:      maxConnections,
	}
}

// AddConnection 添加连接
func (m *DefaultConnectionManager) AddConnection(conn Connection) error {
	if conn == nil {
		return errors.NewErrCode(errors.ErrWSInvalidConnection, "无效的连接")
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 检查最大连接数限制
	if len(m.connections)+len(m.connections) >= m.maxConnections {
		return errors.NewErrCode(errors.ErrWSMaxConnectionsReached, "连接数已达上限")
	}

	// 添加到连接映射
	m.unauthedConnections[conn.GetRemoteAddr().String()] = conn
	return nil
}

// AuthenticateConnection 认证连接
func (m *DefaultConnectionManager) AuthenticateConnection(conn Connection) error {
	if conn == nil {
		return errors.NewErrCode(errors.ErrWSInvalidConnection, "无效的连接")
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()

	remoteAddr := conn.GetRemoteAddr().String()
	delete(m.unauthedConnections, remoteAddr)

	m.connections[conn.GetID()] = conn
	return nil
}

// RemoveConnection 移除连接
func (m *DefaultConnectionManager) RemoveConnection(id string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	conn, exists := m.connections[id]
	if !exists {
		return errors.NewErrCode(errors.ErrWSConnectionNotFound, "连接不存在")
	}

	// 从连接映射中移除
	delete(m.connections, id)
	delete(m.unauthedConnections, conn.GetRemoteAddr().String())

	// 关闭连接
	conn.Close()

	return nil
}

// GetConnection 根据ID获取连接
func (m *DefaultConnectionManager) GetConnection(id string) (Connection, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	conn, exists := m.connections[id]
	return conn, exists
}

// GetConnections 获取所有连接
func (m *DefaultConnectionManager) GetConnections(ids ...string) []Connection {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	connections := make([]Connection, 0, len(m.connections))
	for _, v := range ids {
		if conn, exists := m.connections[v]; exists && !conn.IsClosed() {
			connections = append(connections, conn)
		}
	}
	if len(ids) > 0 {
		return connections
	}

	for _, conn := range m.connections {
		if !conn.IsClosed() {
			connections = append(connections, conn)
		}
	}

	return connections
}

// Broadcast 广播消息给所有连接
func (m *DefaultConnectionManager) Broadcast(val any, ids ...string) {
	connections := m.GetConnections(ids...)
	for _, conn := range connections {
		conn.Send(val)
	}
	return
}

// GetConnectionCount 获取连接数量
func (m *DefaultConnectionManager) GetConnectionCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	count := 0
	for _, conn := range m.connections {
		if !conn.IsClosed() {
			count++
		}
	}

	return count
}

// Close 关闭所有连接
func (m *DefaultConnectionManager) Close() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	var lastErr error
	for connID, conn := range m.connections {
		if err := conn.Close(); err != nil {
			lastErr = err
		}
		delete(m.connections, connID)
	}

	// 清空用户连接映射
	m.connections = make(map[string]Connection)

	return lastErr
}
