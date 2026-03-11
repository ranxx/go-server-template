package types

import "github.com/ranxx/go-server-template/internal/constants"

// AdminBombListRequest admin bomb list request
type AdminBombListRequest struct {
	Page       int64               `json:"page" form:"page"`               // 页码
	PageSize   int64               `json:"page_size" form:"page_size"`     // 每页数量
	Keyword    string              `json:"keyword" form:"keyword"`         // 关键词搜索
	HashID     *string             `json:"hash_id" form:"hash_id"`         // 炸弹 Hash ID
	GameType   *constants.GameType `json:"game_type" form:"game_type"`     // 游戏类型
	PayType    *constants.PayType  `json:"pay_type" form:"pay_type"`       // 支付类型
	ActivityID *int64              `json:"activity_id" form:"activity_id"` // 活动ID
	UserIds    []string            `json:"user_ids" form:"user_ids"`       // 用户ID 列表
}

// AdminBombListResponse admin bomb list response
type AdminBombListResponse struct {
	Total int64   `json:"total"` // 总数
	Items []*Bomb `json:"items"` // 列表
}

// AdminBombDeleteRequest admin bomb delete request
type AdminBombDeleteRequest struct {
	Ids []string `json:"ids" binding:"required"` // 炸弹ID列表
}

// AdminBombDeleteResponse admin bomb delete response
type AdminBombDeleteResponse struct {
}

// AdminBombGrabRequest admin bomb grab request
type AdminBombGrabRequest struct {
	Page     int64    `json:"page" form:"page"`           // 页码
	PageSize int64    `json:"page_size" form:"page_size"` // 每页数量
	Keyword  string   `json:"keyword" form:"keyword"`     // 关键词搜索
	BombIds  []string `json:"bomb_ids" form:"bomb_ids"`   // 炸弹ID 列表
	UserIds  []string `json:"user_ids" form:"user_ids"`   // 用户ID 列表
}

// AdminBombGrabResponse admin bomb grab response
type AdminBombGrabResponse struct {
	Total int64             `json:"total"` // 总数
	Items []*BombResultItem `json:"items"` // 列表
}

// AdminBombGrabDeleteRequest admin bomb grab delete request
type AdminBombGrabDeleteRequest struct {
	Ids []string `json:"ids" binding:"required"` // 抢炸弹记录ID列表
}

// AdminBombGrabDeleteResponse admin bomb grab delete response
type AdminBombGrabDeleteResponse struct {
}
