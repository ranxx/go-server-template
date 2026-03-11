package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
)

// AdminActivityListRequest 活动列表请求
type AdminActivityListRequest struct {
	Page      int64                    `json:"page" form:"page"`             // 页码
	PageSize  int64                    `json:"page_size" form:"page_size"`   // 每页数量
	Types     []constants.ActivityType `json:"types" form:"types"`           // 活动类型列表
	GameTypes []constants.GameType     `json:"game_types" form:"game_types"` // 游戏类型列表
	ItemIds   []constants.Item         `json:"item_ids" form:"item_ids"`     // 余额类型列表
	UserIds   []string                 `json:"user_ids" form:"user_ids"`     // 用户ID 列表
}

// AdminActivityListResponse 活动列表响应
type AdminActivityListResponse struct {
	Total int64       `json:"total"` // 总记录数
	Items []*Activity `json:"items"` // 活动列表
}

// AdminActivityDeleteRequest 活动删除请求
type AdminActivityDeleteRequest struct {
	Ids []int64 `json:"ids" binding:"required"` // 活动ID列表
}

// AdminActivityDeleteResponse 活动删除响应
type AdminActivityDeleteResponse struct {
}
