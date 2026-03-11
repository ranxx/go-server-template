package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
)

// GameMatchRequest 游戏匹配请求
type GameMatchRequest struct {
	GameType constants.GameType `json:"game_type"`         // 游戏类型
	RoomID   string             `json:"room_id,omitempty"` // 如果有房间ID则表示 房间匹配
}

// GameMatchResponse 游戏匹配响应
type GameMatchResponse struct {
	GameType constants.GameType `json:"game_type"` // 游戏类型
}

// GameMatchNotify 游戏匹配通知
type GameMatchNotify struct {
	GameType constants.GameType `json:"game_type"`         // 游戏类型
	RoomID   string             `json:"room_id,omitempty"` // 如果有房间ID则表示 房间匹配
}

// GameMatchCancelRequest 取消匹配请求
type GameMatchCancelRequest struct {
}

// GameMatchCancelResponse 取消匹配响应
type GameMatchCancelResponse struct {
}

// GameMatchCancelNotify 游戏匹配通知
type GameMatchCancelNotify struct {
	RoomID string `json:"room_id,omitempty"` // 如果有房间ID则表示 房间匹配
}

// GameMatchSuccessNotify 游戏匹配成功通知
type GameMatchSuccessNotify struct {
	GameType constants.GameType   `json:"game_type"` // 游戏类型
	RoomID   string               `json:"room_id"`   // 房间ID
	Users    []*models.UserSimple `json:"users"`     // 匹配到的用户列表
}
