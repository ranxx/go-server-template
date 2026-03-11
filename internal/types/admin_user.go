package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/shopspring/decimal"
)

// AdminUserLoginRequest admin user login request
type AdminUserLoginRequest struct {
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
}

// AdminUserLoginResponse admin user login response
type AdminUserLoginResponse struct {
	Token string `json:"token"`          // 自己的 token
	User  *User  `json:"user,omitempty"` // 用户信息
}

// AdminUserListRequest admin user list request
type AdminUserListRequest struct {
	Page          int64               `json:"page" form:"page"`                       // 页码
	PageSize      int64               `json:"page_size" form:"page_size"`             // 每页数量
	Keyword       string              `json:"keyword" form:"keyword"`                 // 关键词搜索
	OliveMemberID *string             `json:"olive_member_id" form:"olive_member_id"` // Olive 会员ID
	PrivyID       *string             `json:"privy_id" form:"privy_id"`               // Privy ID
	Type          *constants.UserType `json:"type" form:"type"`                       // 用户类型
	Name          *string             `json:"name" form:"name"`                       // 用户名
	UserIds       []string            `json:"user_ids" form:"user_ids"`               // 用户ID 列表
}

// AdminUserListResponse admin user list response
type AdminUserListResponse struct {
	Total int64   `json:"total"` // 总数
	Items []*User `json:"items"` // 用户列表
}

// AdminUserUpdateRequest admin user update request
type AdminUserUpdateRequest struct {
	ID                 string           `json:"id" binding:"required"` // 用户ID
	Name               *string          `json:"name"`                  // 用户名
	PrivyID            *string          `json:"privy_id"`              // Privy ID
	Avatar             *string          `json:"avatar"`                // 头像
	NickName           *string          `json:"nick_name"`             // 昵称
	Pwd                *string          `json:"pwd"`                   // 密码
	OliveMemberID      *string          `json:"olive_member_id"`       // Olive Member ID
	AppleDeviceToken   *string          `json:"apple_device_token"`    // Apple 设备令牌
	AppleActivityToken *string          `json:"apple_activity_token"`  // Apple Live Activities 令牌
	AppleBundleID      *string          `json:"apple_bundle_id"`       // Apple Bundle ID
	InviteCode         *string          `json:"invite_code"`           // 邀请码
	CACode             *string          `json:"ca_code"`               // CA 代码
	StoreCredit        *decimal.Decimal `json:"store_credit"`          // 商店积分
	PromoBalance       *decimal.Decimal `json:"promo_balance"`         // 促销余额
	FrozenPromoBalance *decimal.Decimal `json:"frozen_promo_balance"`  // 冻结促销余额
	BidTicket          *int64           `json:"bid_ticket"`            // 出价券数量
	Robot              *bool            `json:"robot"`                 // 是否为机器人
	Items              *models.Items    `json:"items"`                 // 道具列表
	Type               *int64           `json:"type"`                  // 用户类型
}

// AdminUserUpdateResponse admin user update response
type AdminUserUpdateResponse struct {
}

// AdminUserDeleteRequest admin user delete request
type AdminUserDeleteRequest struct {
	Ids []string `json:"ids" binding:"required"` // 用户ID列表
}

// AdminUserDeleteResponse admin user delete response
type AdminUserDeleteResponse struct {
}
