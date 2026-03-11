package types

// Invite 邀请结构体
type Invite struct {
	ID            int64  `json:"id"`
	UserID        string `json:"user_id,omitempty"`
	InvitedUserID string `json:"invited_user_id,omitempty"` // 被邀请用户ID
	InviteCode    string `json:"invite_code,omitempty"`     // 邀请码
	CreatedAt     int64  `json:"created_at"`                // 创建时间 Unix 时间戳（秒）
}
