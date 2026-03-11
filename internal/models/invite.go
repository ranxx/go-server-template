package models

import "github.com/ranxx/go-server-template/internal/db"

// Invite 邀请
type Invite struct {
	db.Base

	UserID        string `gorm:"column:user_id;type:varchar(64);index:idx_user_id;comment:用户ID"`
	InvitedUserID string `gorm:"column:invited_user_id;type:varchar(64);index:idx_invited_user_id;comment:被邀请用户ID"`
	InviteCode    string `gorm:"column:invite_code;type:varchar(64);unique;comment:邀请码"`
	Version       int64  `gorm:"column:version;type:bigint;default:1;comment:版本号"`
}

// TableName ...
func (*Invite) TableName() string {
	return "invites"
}
