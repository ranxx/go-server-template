package room

import (
	"sync"
	"time"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/errors"
)

var (
	_ Roomer = &DefaultRoom{}
)

// User user
type User interface {
	GetID() string

	Send(data any) error

	IsClosed() bool

	GetMetadata(key any) (any, bool)
}

// Roomer 房间接口
type Roomer interface {
	Baser

	Has(userID string) bool

	AddUser(u User) error
	RemoveUser(userID string) error
	RangeUsers() map[string]User

	AddWatch(u User) error
	RemoveWatch(userID string) error
	RangeWatchs() map[string]User

	RangeAll() map[string]User

	Broadcast(message any, excludeUserID ...string) error
	BroadcastUsers(message any, excludeUserID ...string) error
	BroadcastWatchs(message any, excludeUserID ...string) error

	Handle(v any)
	Run()
}

// DefaultRoom 默认房间实现，实现 Roomer 接口
type DefaultRoom struct {
	*Base
	mutex     sync.RWMutex
	closed    bool
	closeChan chan struct{}
}

// NewDefaultRoom 创建默认房间
func NewDefaultRoom(base *Base) *DefaultRoom {
	if base.Metadata == nil {
		base.Metadata = make(map[any]any)
	}
	if base.CreatedAt.IsZero() {
		base.CreatedAt = time.Now()
	}
	return &DefaultRoom{
		Base:      base,
		mutex:     sync.RWMutex{},
		closed:    false,
		closeChan: make(chan struct{}),
	}
}

// GetBase 获取房间基础信息
func (r *DefaultRoom) GetBase() *Base {
	return r.Base
}

// // GetID 获取房间ID
// func (r *DefaultRoom) GetID() string {
// 	return r.id
// }

// // GetName 获取房间名称
// func (r *DefaultRoom) GetName() string {
// 	return r.name
// }

// // GetType 获取房间类型
// func (r *DefaultRoom) GetType() constants.GameType {
// 	return r.roomType
// }

// // SetType 设置房间类型
// func (r *DefaultRoom) SetType(roomType constants.GameType) {
// 	r.mutex.Lock()
// 	defer r.mutex.Unlock()
// 	r.roomType = roomType
// }

// Has 检查用户是否在房间内（作为玩家或观战者）
func (r *DefaultRoom) Has(userID string) bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	_, inUsers := r.Base.Users[userID]
	_, inWatchers := r.Base.Watchers[userID]
	return inUsers || inWatchers
}

// AddUser 添加用户（玩家）
func (r *DefaultRoom) AddUser(conn User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.closed {
		return errors.NewErrCode(errors.ErrRoomClosed, "房间已关闭")
	}

	// 从连接元数据中获取用户ID
	userIDVal, ok := conn.GetMetadata(constants.MetadataUserIDKey)
	if !ok {
		return errors.NewErrCode(errors.ErrBadRequest, "连接缺少用户ID")
	}

	userID, ok := userIDVal.(string)
	if !ok {
		return errors.NewErrCode(errors.ErrBadRequest, "用户ID格式错误")
	}

	delete(r.Base.Watchers, userID)
	r.Base.Users[userID] = conn
	return nil
}

// RemoveUser 移除用户
func (r *DefaultRoom) RemoveUser(userID string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	delete(r.Base.Users, userID)
	return nil
}

// RangeUsers 获取所有用户连接
func (r *DefaultRoom) RangeUsers() map[string]User {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	result := make(map[string]User)
	for userID, conn := range r.Base.Users {
		result[userID] = conn
	}
	return result
}

// AddWatch 添加观战者
func (r *DefaultRoom) AddWatch(conn User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.closed {
		return errors.NewErrCode(errors.ErrRoomClosed, "房间已关闭")
	}

	// 从连接元数据中获取用户ID
	userIDVal, ok := conn.GetMetadata(constants.MetadataUserIDKey)
	if !ok {
		return errors.NewErrCode(errors.ErrBadRequest, "连接缺少用户ID")
	}

	userID, ok := userIDVal.(string)
	if !ok {
		return errors.NewErrCode(errors.ErrBadRequest, "用户ID格式错误")
	}

	// 检查用户是否已经是玩家
	if _, exists := r.Base.Users[userID]; exists {
		return errors.NewErrCode(errors.ErrBadRequest, "玩家不能同时观战")
	}

	r.Base.Watchers[userID] = conn
	return nil
}

// RemoveWatch 移除观战者
func (r *DefaultRoom) RemoveWatch(userID string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	delete(r.Base.Watchers, userID)
	return nil
}

// RangeWatchs 获取所有观战者连接
func (r *DefaultRoom) RangeWatchs() map[string]User {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	result := make(map[string]User)
	for userID, conn := range r.Base.Watchers {
		result[userID] = conn
	}
	return result
}

// RangeAll 获取所有连接（玩家+观战者）
func (r *DefaultRoom) RangeAll() map[string]User {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	result := make(map[string]User)
	for userID, conn := range r.Base.Users {
		result[userID] = conn
	}
	for userID, conn := range r.Base.Watchers {
		result[userID] = conn
	}
	return result
}

// Broadcast 广播消息给所有人（玩家+观战者）
func (r *DefaultRoom) Broadcast(message any, excludeUserID ...string) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	excludeMap := make(map[string]bool)
	for _, userID := range excludeUserID {
		excludeMap[userID] = true
	}

	var lastErr error

	// 发送给玩家
	for userID, conn := range r.Base.Users {
		if !excludeMap[userID] && conn != nil && !conn.IsClosed() {
			if err := conn.Send(message); err != nil {
				lastErr = err
			}
		}
	}

	// 发送给观战者
	for userID, conn := range r.Base.Watchers {
		if !excludeMap[userID] && conn != nil && !conn.IsClosed() {
			if err := conn.Send(message); err != nil {
				lastErr = err
			}
		}
	}

	return lastErr
}

// BroadcastUsers 广播消息给所有玩家
func (r *DefaultRoom) BroadcastUsers(message any, excludeUserID ...string) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	excludeMap := make(map[string]bool)
	for _, userID := range excludeUserID {
		excludeMap[userID] = true
	}

	var lastErr error
	for userID, conn := range r.Base.Users {
		if !excludeMap[userID] && conn != nil && !conn.IsClosed() {
			if err := conn.Send(message); err != nil {
				lastErr = err
			}
		}
	}
	return lastErr
}

// BroadcastWatchs 广播消息给所有观战者
func (r *DefaultRoom) BroadcastWatchs(message any, excludeUserID ...string) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	excludeMap := make(map[string]bool)
	for _, userID := range excludeUserID {
		excludeMap[userID] = true
	}

	var lastErr error
	for userID, conn := range r.Base.Watchers {
		if !excludeMap[userID] && conn != nil && !conn.IsClosed() {
			if err := conn.Send(message); err != nil {
				lastErr = err
			}
		}
	}
	return lastErr
}

// // GetMetadatas 获取所有元数据
// func (r *DefaultRoom) GetMetadatas() map[any]any {
// 	r.mutex.RLock()
// 	defer r.mutex.RUnlock()

// 	result := make(map[any]any)
// 	for k, v := range r.Base.Metadata {
// 		result[k] = v
// 	}
// 	return result
// }

// // GetMetadata 获取指定元数据
// func (r *DefaultRoom) GetMetadata(key any) (any, bool) {
// 	r.mutex.RLock()
// 	defer r.mutex.RUnlock()

// 	val, ok := r.Base.Metadata[key]
// 	return val, ok
// }

// // SetMetadata 设置元数据
// func (r *DefaultRoom) SetMetadata(key any, value any) {
// 	r.mutex.Lock()
// 	defer r.mutex.Unlock()
// 	r.Base.Metadata[key] = value
// }

// Handle 处理消息（待实现）
func (r *DefaultRoom) Handle(v any) {
	// 具体的消息处理逻辑由具体的游戏模块实现
	// 这里可以根据消息类型分发到不同的处理器
}

// Run 运行房间（待实现）
func (r *DefaultRoom) Run() {
	// 房间运行逻辑，比如游戏循环、定时任务等
	// 具体实现由业务模块决定
	if r.Base.Run == nil {
		return
	}
	r.Base.Run.Run(r)
}

// IsEmpty 检查房间是否为空
func (r *DefaultRoom) IsEmpty() bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return len(r.Base.Users) == 0 && len(r.Base.Watchers) == 0
}

// Close 关闭房间
func (r *DefaultRoom) Close() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.closed = true

	// 清空用户和观战者
	r.Base.Users = make(map[string]User)
	r.Base.Watchers = make(map[string]User)

	return nil
}

// RegisterTimer regist timer
func (r *DefaultRoom) RegisterTimer(d time.Duration, f func()) {
	go func() {
		t := time.NewTicker(d)
		for {
			if r.closed {
				return
			}
			select {
			case <-t.C:

			case <-r.closeChan:
				return
			}
		}
	}()
}
