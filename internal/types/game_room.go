package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
)

// Room 游戏房间
type Room struct {
	ID     string               `json:"id" comment:"房间ID"`
	Name   string               `json:"name" comment:"房间名称"`
	Status constants.RoomStatus `json:"status" comment:"房间状态"`
	Type   constants.GameType   `json:"type" comment:"游戏类型"`
	Owner  string               `json:"owner" comment:"房主ID"` // 房主ID
	Users  []*models.UserSimple `json:"users" comment:"用户列表"`
	Watchs []*models.UserSimple `json:"watchs" comment:"观战列表"`
}

// GameRoomCreateRequest 创建游戏房间请求
type GameRoomCreateRequest struct {
	Name string `json:"name" comment:"房间名称"`
}

// GameRoomCreateResponse 创建游戏房间响应
type GameRoomCreateResponse struct {
	Room
}

// GameRoomJoinRequest 加入游戏房间请求
type GameRoomJoinRequest struct {
	ID string `json:"id"`
}

// GameRoomJoinResponse 加入游戏房间响应
type GameRoomJoinResponse struct {
	Room
}

// GameRoomJoinNotify 加入房间通知
type GameRoomJoinNotify struct {
	ID    string               `json:"id"`
	Users []*models.UserSimple `json:"users"` // 新加入的用户
}

// GameRoomLeaveRequest 离开房间请求
type GameRoomLeaveRequest struct {
	ID string `json:"id"`
}

// GameRoomLeaveResponse 离开房间响应
type GameRoomLeaveResponse struct {
}

// GameRoomLeaveNotify 离开房间通知
type GameRoomLeaveNotify struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
}

// GameRoomDismissRequest 解散房间请求
type GameRoomDismissRequest struct {
	ID string `json:"id"`
}

// GameRoomDismissResponse 解散房间响应
type GameRoomDismissResponse struct {
}

// GameRoomDismissNotify 解散房间通知
type GameRoomDismissNotify struct {
	ID string `json:"id"`
}

// GameRoomStartSelectGameRequest 开始选择游戏请求
type GameRoomStartSelectGameRequest struct {
	ID string `json:"id"`
}

// GameRoomStartSelectGameResponse 开始选择游戏响应
type GameRoomStartSelectGameResponse struct {
	ID string `json:"id"`
}

// GameRoomStartSelectGameNotify 开始选择游戏通知
type GameRoomStartSelectGameNotify struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
}

// GameRoomSelectGameRequest 选择游戏请求
type GameRoomSelectGameRequest struct {
	ID   string             `json:"id"`
	Type constants.GameType `json:"type"`
	Data map[string]any     `json:"data"`
}

// GameRoomSelectGameResponse 选择游戏响应
type GameRoomSelectGameResponse struct {
}

// GameRoomSelectGameNotify 选择游戏通知
type GameRoomSelectGameNotify struct {
	ID     string             `json:"id"`
	UserID string             `json:"user_id"`
	Type   constants.GameType `json:"type"`
	Data   map[string]any     `json:"data"`
}

// GameRoomModifyRequest 修改房间信息请求
type GameRoomModifyRequest struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Data map[string]any `json:"data"`
}

// GameRoomModifyResponse 修改房间信息响应
type GameRoomModifyResponse struct {
}

// GameRoomModifyNotify 修改房间信息通知
type GameRoomModifyNotify struct {
	ID     string         `json:"id"`
	Name   string         `json:"name"`
	UserID string         `json:"user_id"`
	Data   map[string]any `json:"data"`
}

// GameRoomListRequest 获取房间列表请求
type GameRoomListRequest struct {
}

// GameRoomListResponse 游戏房间
type GameRoomListResponse struct {
	Rooms []*Room `json:"rooms"`
}
