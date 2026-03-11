package core

import (
	"fmt"
	"sync"
	"time"
)

// Invite 游戏邀请
type Invite struct {
	RoomID string
	UserID int64
	Now    time.Time
}

// IsExpired 检查邀请是否过期（5分钟后过期）
func (i *Invite) IsExpired() bool {
	return time.Since(i.Now) > time.Minute*5
}

// InviteManager 游戏邀请管理器
type InviteManager struct {
	inviates map[string]*Invite // key: roomID_userID
	l        sync.RWMutex
}

// NewInviteManager 创建新的邀请管理器
func NewInviteManager() *InviteManager {
	return &InviteManager{
		inviates: make(map[string]*Invite),
	}
}

// Invite 创建邀请
func (m *InviteManager) Invite(roomID string, userID int64) string {
	m.l.Lock()
	defer m.l.Unlock()

	key := fmt.Sprintf("%s_%d", roomID, userID)
	m.inviates[key] = &Invite{
		RoomID: roomID,
		UserID: userID,
		Now:    time.Now(),
	}
	return key
}

// Has 检查是否存在邀请
func (m *InviteManager) Has(roomID string, userID int64) (*Invite, bool) {
	m.l.RLock()
	defer m.l.RUnlock()

	key := fmt.Sprintf("%s_%d", roomID, userID)
	inviate, exists := m.inviates[key]
	if !exists || inviate.IsExpired() {
		return nil, false
	}
	return inviate, true
}
