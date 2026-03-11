package types

// GameTurntableCreateRequest 创建转盘游戏请求
type GameTurntableCreateRequest struct {
	RoomID string `json:"room_id"`
}

// GameTurntableCreateResponse 创建转盘游戏响应
type GameTurntableCreateResponse struct {
}

// GameTurntableCreateNotify 创建转盘游戏通知
type GameTurntableCreateNotify struct {
	RoomID string `json:"room_id"`
	UserID string `json:"user_id"`
}

// GameTurntableSettleNotify 转盘游戏结算通知
type GameTurntableSettleNotify struct {
	RoomID string   `json:"room_id"`
	Loser  string   `json:"loser"`  // 输的用户ID
	Winers []string `json:"winers"` // 赢的用户ID列表
}

// GameTurntableStartRequest 转盘游戏开始请求
type GameTurntableStartRequest struct {
	RoomID string `json:"room_id"`
}

// GameTurntableStartResponse 转盘游戏开始响应
type GameTurntableStartResponse struct {
	RoomID string `json:"room_id"`
}

// GameTurntableStartNotify 转盘游戏开始通知
type GameTurntableStartNotify struct {
	RoomID string `json:"room_id"`
	UserID string `json:"user_id"`
}
