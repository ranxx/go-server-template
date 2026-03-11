package types

// GameCoinFlipRequest 猜硬币请求
type GameCoinFlipRequest struct {
	Side int64 `json:"side"` // 玩家选择的硬币面 1 - 正面, 0 - 反面
}

// GameCoinFlipResponse 猜硬币响应
type GameCoinFlipResponse struct {
	Side   int64 `json:"side"`   // 玩家选择的硬币面 1 - 正面, 0 - 反面
	Result int64 `json:"result"` // 硬币结果 1 - 正面, 0 - 反面
}
