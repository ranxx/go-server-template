package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
)

// GameHistoryItem 游戏历史项
type GameHistoryItem struct {
	ID        int64                `json:"id"`
	UserID    string               `json:"user_id,omitempty"`
	Name      string               `json:"name"`
	Type      constants.GameType   `json:"type"`
	Owner     *models.UserSimple   `json:"owner"`
	Users     []*models.UserSimple `json:"users"`
	Status    constants.GameStatus `json:"status"`
	CreatedAt int64                `json:"created_at"` // 创建时间 Unix 时间戳（秒）
	Finish    bool                 `json:"finish"`
	Extra     *models.GameExtra    `json:"extra"`

	// Settle 游戏结算数据，根据游戏类型(type)返回不同结构:
	// - coin: models.GameCoin (抛硬币)
	// - turntable_single: models.GameTurntableSingle (单人转盘)
	// - turntable: models.GameTurntableV1 (多人转盘)
	// - timberman: models.GameGameTypeTimberman (伐木游戏)
	Settle any `json:"settle" swaggertype:"object"`
}

// GameHistoryRequest 游戏历史请求
type GameHistoryRequest struct {
	Page int64 `json:"page" form:"page"`
	Size int64 `json:"size" form:"size"`
}

// GameHistoryResponse 游戏历史响应
type GameHistoryResponse struct {
	Total int64              `json:"total"`
	Items []*GameHistoryItem `json:"items"`
}
