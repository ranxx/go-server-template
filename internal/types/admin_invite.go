package types

// AdminInviteListRequest admin invite list request
type AdminInviteListRequest struct {
	Page          int64    `json:"page" form:"page"`                       // 页码
	PageSize      int64    `json:"page_size" form:"page_size"`             // 每页数量
	Keyword       string   `json:"keyword" form:"keyword"`                 // 关键词搜索
	InviteCode    *string  `json:"invite_code" form:"invite_code"`         // 邀请码搜索
	InvitedUserID *string  `json:"invited_user_id" form:"invited_user_id"` // 被邀请用户ID搜索
	UserIds       []string `json:"user_ids" form:"user_ids"`               // 用户ID 列表
}

// AdminInviteListResponse admin invite list response
type AdminInviteListResponse struct {
	Total int64     `json:"total"` // 总数
	Items []*Invite `json:"items"` // 列表
}

// AdminInviteUpdateRequest admin invite update request
type AdminInviteUpdateRequest struct {
	ID            int64   `json:"id" binding:"required"` // 邀请ID
	InvitedUserID *string `json:"invited_user_id"`       // 被邀请用户ID
	InviteCode    *string `json:"invite_code"`           // 邀请码
}

// AdminInviteUpdateResponse admin invite update response
type AdminInviteUpdateResponse struct {
}

// AdminInviteDeleteRequest admin invite delete request
type AdminInviteDeleteRequest struct {
	Ids []int64 `json:"ids" binding:"required"` // 邀请ID列表
}

// AdminInviteDeleteResponse admin invite delete response
type AdminInviteDeleteResponse struct {
}
