package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/shopspring/decimal"
)

// Activity 活动
type Activity struct {
	ID        int64                  `json:"id"`                  // 活动ID
	Type      constants.ActivityType `json:"type"`                // 活动类型
	UserID    string                 `json:"user_id,omitempty"`   // 用户ID
	Score     int64                  `json:"score,omitempty"`     // 积分（如果有）
	ItemID    constants.Item         `json:"item_id,omitempty"`   // 物品ID
	Balance   *decimal.Decimal       `json:"balance,omitempty"`   // 金额（如果有）
	GameType  constants.GameType     `json:"game_type,omitempty"` // 游戏类型（如果有）
	CreatedAt int64                  `json:"created_at"`          // 创建时间 Unix 时间戳（秒）
}

// ActivityListRequest 活动列表请求
type ActivityListRequest struct {
	Page     int64                   `json:"page" form:"page"`           // 页码
	PageSize int64                   `json:"page_size" form:"page_size"` // 每页数量
	Type     *constants.ActivityType `json:"type" form:"type"`           // 活动类型
	GameType *constants.GameType     `json:"game_type" form:"game_type"` // 游戏类型
}

// ActivityListResponse 活动列表响应
type ActivityListResponse struct {
	Total int64       `json:"total"` // 总记录数
	Items []*Activity `json:"items"` // 活动列表
}
