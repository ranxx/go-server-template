package room

import (
	"sync"
	"time"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

var _ Manager = &DefaultRoomManager{}

// Manager 房间管理器接口
type Manager interface {
	// CreateRoom 创建房间
	AddRoom(room Roomer) error
	// GetRoom 获取房间
	GetRoom(roomID string) (Roomer, bool)
	// GetAllRooms 获取所有房间
	GetAllRooms() map[string]Roomer
	// GetRoomUser 获取房间用户
	GetRoomUser(roomID string) (map[string]User, bool)
	// DeleteRoom 删除房间
	DeleteRoom(roomID string) error
	// GetRooms 获取所有房间
	GetRooms() map[string]Roomer
	// GetRoomsByType 根据类型获取房间
	GetRoomsByType(roomType constants.GameType) []Roomer
	// GetUserRooms 获取用户加入的房间
	GetUserRooms(userID string) []Roomer
	// JoinRoom 用户加入房间
	JoinRoom(roomID string, u User, asSpectator bool) error
	// LeaveRoom 用户离开房间
	LeaveRoom(roomID string, userID string) error
	// LeaveAllRooms 用户离开所有房间
	LeaveAllRooms(userID string) error
	// BroadcastToRoom 向房间广播消息
	BroadcastToRoom(roomID string, message any) error
	// Close 关闭管理器
	Close() error
	// StartRoomRun 启动房间运行逻辑
	StartRoomRun(room Roomer)
}

// DefaultRoomManager 默认房间管理器实现
type DefaultRoomManager struct {
	rooms       map[string]Roomer
	userRooms   map[string][]string // userID -> []roomID
	mutex       sync.RWMutex
	maxRooms    int
	autoCleanup bool
	closeChan   chan struct{}
}

// NewDefaultRoomManager 创建默认房间管理器
func NewDefaultRoomManager(maxRooms int, autoCleanup bool) *DefaultRoomManager {
	if maxRooms <= 0 {
		maxRooms = 10000
	}

	return &DefaultRoomManager{
		rooms:       make(map[string]Roomer),
		userRooms:   make(map[string][]string),
		maxRooms:    maxRooms,
		closeChan:   make(chan struct{}),
		autoCleanup: autoCleanup,
	}
}

// AddRoom 添加房间
func (rm *DefaultRoomManager) AddRoom(room Roomer) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if len(rm.rooms) >= rm.maxRooms {
		return errors.NewErrCode(errors.ErrMaxRoomsReached, "房间数量已达上限")
	}
	if _, exists := rm.rooms[room.GetID()]; exists {
		return errors.NewErrCode(errors.ErrRoomAlreadyExists, "房间已存在")
	}
	rm.rooms[room.GetID()] = room
	return nil
}

// GetRoom 获取房间
func (rm *DefaultRoomManager) GetRoom(roomID string) (Roomer, bool) {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	room, exists := rm.rooms[roomID]
	return room, exists
}

// GetAllRooms 获取所有房间
func (rm *DefaultRoomManager) GetAllRooms() map[string]Roomer {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	result := make(map[string]Roomer)
	for id, room := range rm.rooms {
		result[id] = room
	}
	return result
}

// GetRoomUser 获取房间用户
func (rm *DefaultRoomManager) GetRoomUser(roomID string) (map[string]User, bool) {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	room, exists := rm.rooms[roomID]
	if !exists {
		return nil, false
	}

	return room.RangeUsers(), true
}

// DeleteRoom 删除房间
func (rm *DefaultRoomManager) DeleteRoom(roomID string) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	room, exists := rm.rooms[roomID]
	if !exists {
		return errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
	}

	// 关闭房间
	if closer, ok := room.(*DefaultRoom); ok {
		closer.Close()
	}

	// 从房间映射中删除
	delete(rm.rooms, roomID)

	// 从用户房间映射中删除
	for userID, roomIDs := range rm.userRooms {
		newRoomIDs := make([]string, 0, len(roomIDs))
		for _, rid := range roomIDs {
			if rid != roomID {
				newRoomIDs = append(newRoomIDs, rid)
			}
		}

		if len(newRoomIDs) == 0 {
			delete(rm.userRooms, userID)
		} else {
			rm.userRooms[userID] = newRoomIDs
		}
	}

	return nil
}

// GetRooms 获取所有房间
func (rm *DefaultRoomManager) GetRooms() map[string]Roomer {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	result := make(map[string]Roomer)
	for id, room := range rm.rooms {
		result[id] = room
	}
	return result
}

// GetRoomsByType 根据类型获取房间
func (rm *DefaultRoomManager) GetRoomsByType(roomType constants.GameType) []Roomer {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	var result []Roomer
	for _, room := range rm.rooms {
		if room.GetType() == roomType {
			result = append(result, room)
		}
	}
	return result
}

// GetUserRooms 获取用户加入的房间
func (rm *DefaultRoomManager) GetUserRooms(userID string) []Roomer {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	roomIDs, exists := rm.userRooms[userID]
	if !exists {
		return nil
	}

	var result []Roomer
	for _, roomID := range roomIDs {
		if room, exists := rm.rooms[roomID]; exists {
			result = append(result, room)
		}
	}
	return result
}

// JoinRoom 用户加入房间
func (rm *DefaultRoomManager) JoinRoom(roomID string, u User, asSpectator bool) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	room, exists := rm.rooms[roomID]
	if !exists {
		return errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
	}

	var err error
	if asSpectator {
		err = room.AddWatch(u)
	} else {
		err = room.AddUser(u)
	}

	if err != nil {
		return err
	}

	userID := u.GetID()

	// 添加房间到用户房间列表
	if _, exists := rm.userRooms[userID]; !exists {
		rm.userRooms[userID] = make([]string, 0)
	}

	// 检查房间是否已在用户房间列表中
	for _, rid := range rm.userRooms[userID] {
		if rid == roomID {
			return nil // 已在列表中
		}
	}

	rm.userRooms[userID] = append(rm.userRooms[userID], roomID)
	return nil
}

// LeaveRoom 用户离开房间
func (rm *DefaultRoomManager) LeaveRoom(roomID string, userID string) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	room, exists := rm.rooms[roomID]
	if !exists {
		return errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
	}

	// 尝试从玩家中移除
	if err := room.RemoveUser(userID); err != nil {
		// 如果不是玩家，尝试从观战者中移除
		room.RemoveWatch(userID)
	}

	// 从用户房间列表中移除
	if roomIDs, exists := rm.userRooms[userID]; exists {
		newRoomIDs := make([]string, 0, len(roomIDs))
		for _, rid := range roomIDs {
			if rid != roomID {
				newRoomIDs = append(newRoomIDs, rid)
			}
		}

		if len(newRoomIDs) == 0 {
			delete(rm.userRooms, userID)
		} else {
			rm.userRooms[userID] = newRoomIDs
		}
	}

	// 自动清理空房间
	if rm.autoCleanup {
		if defaultRoom, ok := room.(*DefaultRoom); ok && defaultRoom.IsEmpty() {
			rm.deleteRoomUnsafe(roomID)
		}
	}

	return nil
}

// LeaveAllRooms 用户离开所有房间
func (rm *DefaultRoomManager) LeaveAllRooms(userID string) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	roomIDs, exists := rm.userRooms[userID]
	if !exists {
		return nil
	}

	// 从所有房间中移除用户
	for _, roomID := range roomIDs {
		if room, exists := rm.rooms[roomID]; exists {
			room.RemoveUser(userID)
			room.RemoveWatch(userID)

			// 自动清理空房间
			if rm.autoCleanup {
				if defaultRoom, ok := room.(*DefaultRoom); ok && defaultRoom.IsEmpty() {
					rm.deleteRoomUnsafe(roomID)
				}
			}
		}
	}

	// 清空用户房间列表
	delete(rm.userRooms, userID)

	return nil
}

// BroadcastToRoom 向房间广播消息
func (rm *DefaultRoomManager) BroadcastToRoom(roomID string, message any) error {
	room, exists := rm.GetRoom(roomID)
	if !exists {
		return errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
	}

	return room.Broadcast(message)
}

// Close 关闭管理器
func (rm *DefaultRoomManager) Close() error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	// 关闭所有房间
	for _, room := range rm.rooms {
		if defaultRoom, ok := room.(*DefaultRoom); ok {
			defaultRoom.Close()
		}
	}

	rm.rooms = make(map[string]Roomer)
	rm.userRooms = make(map[string][]string)
	return nil
}

// deleteRoomUnsafe 内部使用的删除房间方法（不加锁）
func (rm *DefaultRoomManager) deleteRoomUnsafe(roomID string) {
	room, exists := rm.rooms[roomID]
	if !exists {
		return
	}

	// 关闭房间
	if defaultRoom, ok := room.(*DefaultRoom); ok {
		defaultRoom.Close()
	}

	// 从房间映射中删除
	delete(rm.rooms, roomID)

	// 从用户房间映射中删除
	for userID, roomIDs := range rm.userRooms {
		newRoomIDs := make([]string, 0, len(roomIDs))
		for _, rid := range roomIDs {
			if rid != roomID {
				newRoomIDs = append(newRoomIDs, rid)
			}
		}

		if len(newRoomIDs) == 0 {
			delete(rm.userRooms, userID)
		} else {
			rm.userRooms[userID] = newRoomIDs
		}
	}
}

// StartRoomRun 启动房间运行逻辑
func (rm *DefaultRoomManager) StartRoomRun(room Roomer) {
	go func() {
		defer func() {
			rm.DeleteRoom(room.GetID())
			if r := recover(); r != nil {
				log.Logrus().Errorf("room run panic: %v, stack: %v", r, utils.CurrentGStack())
			}
		}()
		t := time.NewTicker(time.Second)
		for {
			select {
			case <-t.C:
				room.Run()
			}
			if room.GetStatus() == constants.RoomStatusEnd {
				return
			}
		}
	}()
}
