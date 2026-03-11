package types

import "github.com/ranxx/go-server-template/internal/constants"

// AdminGameHistoryListRequest admin game history list request
type AdminGameHistoryListRequest struct {
	Page     int64               `json:"page" form:"page"`           // 页码
	PageSize int64               `json:"page_size" form:"page_size"` // 每页数量
	Keyword  string              `json:"keyword" form:"keyword"`     // 关键词搜索
	Type     *constants.GameType `json:"type" form:"type"`           // 游戏类型
	UserIds  []string            `json:"user_ids" form:"user_ids"`   // 用户ID 列表
}

// AdminGameHistoryListResponse admin game history list response
type AdminGameHistoryListResponse struct {
	Total int64              `json:"total"` // 总数
	Items []*GameHistoryItem `json:"items"` // 列表
}

// AdminGameHistoryDeleteRequest admin game history delete request
type AdminGameHistoryDeleteRequest struct {
	Ids []int64 `json:"ids" binding:"required"` // 游戏历史ID列表
}

// AdminGameHistoryDeleteResponse admin game history delete response
type AdminGameHistoryDeleteResponse struct {
}
