package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
)

// User user
type User struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`                   // 用户名 唯一 可修改
	Avatar      string             `json:"avatar"`                 // 头像
	NickName    string             `json:"nick_name"`              // 昵称
	Email       string             `json:"email,omitempty"`        // 邮箱
	CreatedAt   int64              `json:"created_at"`             // 创建时间 Unix 时间戳（秒）
	InviteCode  string             `json:"invite_code,omitempty"`  // 邀请码 唯一 不可修改
	InviteTotal int64              `json:"invite_total,omitempty"` // 邀请人数
	Type        constants.UserType `json:"type,omitempty"`         // 用户类型
	Robot       *bool              `json:"robot,omitempty"`        // 是否为机器人
	NewUser     bool               `json:"new_user,omitempty"`     // 是否为新用户
	Extra       models.Extra       `json:"extra,omitempty"`        // 额外信息
}

// UserRegisterRequest user register request
type UserRegisterRequest struct {
}

// UserRegisterResponse user register response
type UserRegisterResponse struct {
}

// UserLoginRequest user login request
type UserLoginRequest struct {
}

// UserLoginResponse user login response
type UserLoginResponse struct {
	First bool   `json:"first,omitempty"` // 是否首次登录
	Token string `json:"token"`           // 自己的 token
	User  *User  `json:"user,omitempty"`  // 用户信息
}

// UserGetProfileRequest user register request
type UserGetProfileRequest struct {
	Name string `json:"name" uri:"name" from:"name"` // 查别人的资料时需要传用户名
}

// UserGetProfileResponse user get profile response
type UserGetProfileResponse struct {
	User *User `json:"user"` // 用户信息
}

// UserNameRequest user name request
type UserNameRequest struct {
	Name string `json:"name" binding:"required"`
}

// UserNameResponse user name response
type UserNameResponse struct {
	Exist     bool   `json:"exist"`               // 是否存在
	Recommend string `json:"recommend,omitempty"` // 推荐用户名
}

// UserNameExistRequest user name exist request
type UserNameExistRequest struct {
	Name string `json:"name" binding:"required"`
}

// UserNameExistResponse user name exist response
type UserNameExistResponse struct {
	Exist bool `json:"exist"` // 是否存在
}

// UserNickNameRequest nick name request
type UserNickNameRequest struct {
	NickName string `json:"nick_name" binding:"required"`
}

// UserNickNameResponse nick name response
type UserNickNameResponse struct {
}

// UserAvatarRequest user avatar request
type UserAvatarRequest struct {
	Avatar string `json:"avatar" binding:"required"`
}

// UserAvatarResponse user avatar response
type UserAvatarResponse struct {
}

// UserInviteRequest user invite request
type UserInviteRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}

// UserInviteResponse user invite response
type UserInviteResponse struct {
}

// UserSearchRequest user search request
type UserSearchRequest struct {
	Keyword string `json:"keyword" form:"keyword" binding:"required"`
}

// UserSearchResponse user search response
type UserSearchResponse struct {
	Users []*models.UserSimple `json:"users"`
}

// UserDeleteRequest user delete request
type UserDeleteRequest struct {
}

// UserDeleteResponse user delete response
type UserDeleteResponse struct {
}
