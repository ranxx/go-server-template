package types

// Setting 版本控制表
type Setting struct {
	NewUserDays int `json:"new_user_days"` // 注册后X天为新用户
}

// SettingRequest 设置请求
type SettingRequest struct {
}

// SettingResponse 设置响应
type SettingResponse struct {
	Setting *Setting `json:"setting,omitempty"` // 设置
}

// SettingNewUserDaysRequest 新用户天数设置请求
type SettingNewUserDaysRequest struct {
	NewUserDays int `json:"new_user_days"` // 注册后X天为新用户
}

// SettingNewUserDaysResponse 新用户天数设置响应
type SettingNewUserDaysResponse struct {
}
