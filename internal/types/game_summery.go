package types

import "github.com/shopspring/decimal"

// GameSummeryRequest 游戏总结请求
type GameSummeryRequest struct {
}

// GameSummeryResponse 游戏总结响应
type GameSummeryResponse struct {
	Balance decimal.Decimal `json:"balance"`
}
