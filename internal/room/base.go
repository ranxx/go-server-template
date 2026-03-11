package room

import (
	"time"

	"github.com/ranxx/go-server-template/internal/constants"
)

// Run 房间运行逻辑函数
type Run func(room Roomer)

// Run 执行房间运行逻辑
func (r Run) Run(room Roomer) {
	r(room)
}

// Runer 房间运行逻辑接口
type Runer interface {
	Run(room Roomer)
}

var _ Baser = &Base{}

// Baser 房间基础信息接口
type Baser interface {
	GetID() string
	GetName() string
	SetName(name string)
	GetType() constants.GameType
	SetType(roomType constants.GameType)
	GetStatus() constants.RoomStatus
	SetStatus(status constants.RoomStatus)
	GetUsers() map[string]User
	GetWatchers() map[string]User
	GetOwner() string
	SetOwner(ownerID string)
	GetMetadatas() map[any]any
	GetMetadata(key any) (any, bool)
	SetMetadata(key any, value any) Baser
	RegisterRun(Runer)
}

// Base 房间基础信息
type Base struct {
	ID        string
	Name      string
	Type      constants.GameType
	Status    constants.RoomStatus
	CreatedAt time.Time
	Users     map[string]User // 玩家连接
	Watchers  map[string]User // 观战者连接
	Owner     string          // 房主ID
	Metadata  map[any]any     // 房间元数据
	Run       Runer           // 房间运行逻辑
}

// GetID 获取房间ID
func (b *Base) GetID() string {
	return b.ID
}

// GetName 获取房间名称
func (b *Base) GetName() string {
	return b.Name
}

// SetName 设置房间名称
func (b *Base) SetName(name string) {
	b.Name = name
}

// GetType 获取房间类型
func (b *Base) GetType() constants.GameType {
	return b.Type
}

// SetType 设置房间类型
func (b *Base) SetType(roomType constants.GameType) {
	b.Type = roomType
}

// GetStatus 获取房间状态
func (b *Base) GetStatus() constants.RoomStatus {
	return b.Status
}

// SetStatus 设置房间状态
func (b *Base) SetStatus(status constants.RoomStatus) {
	b.Status = status
}

// GetUsers 获取房间创建时间
func (b *Base) GetUsers() map[string]User {
	return b.Users
}

// GetWatchers 获取房间观战者
func (b *Base) GetWatchers() map[string]User {
	return b.Watchers
}

// GetOwner 获取房主ID
func (b *Base) GetOwner() string {
	return b.Owner
}

// SetOwner 设置房主ID
func (b *Base) SetOwner(ownerID string) {
	b.Owner = ownerID
}

// GetMetadatas 获取房间元数据
func (b *Base) GetMetadatas() map[any]any {
	return b.Metadata
}

// GetMetadata 获取房间元数据
func (b *Base) GetMetadata(key any) (any, bool) {
	val, ok := b.Metadata[key]
	return val, ok
}

// SetMetadata 设置房间元数据
func (b *Base) SetMetadata(key any, value any) Baser {
	b.Metadata[key] = value
	return b
}

// RegisterRun 注册房间运行逻辑
func (b *Base) RegisterRun(r Runer) {
	b.Run = r
}
