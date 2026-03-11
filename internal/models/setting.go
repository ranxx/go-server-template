package models

// Setting 版本控制表
type Setting struct {
	Email       SettingEmail `json:"email"`         // 邮箱设置
	State       SettingState `json:"state"`         // 州设置
	NewUserDays int          `json:"new_user_days"` // 注册后X天为新用户
}

// TableName ...
func (*Setting) TableName() string {
	return "settings"
}

// SettingEmail 邮箱设置
type SettingEmail struct {
	Enabled      bool     `json:"enabled"`       // 是否启用邮箱限制
	EmailDomains []string `json:"email_domains"` // 可接受的邮箱域列表
}

// SettingState 州设置
type SettingState struct {
	Enabled       bool     `json:"enabled"`        // 是否启用州限制
	AllowedStates []string `json:"allowed_states"` // 允许使用的州列表
}
