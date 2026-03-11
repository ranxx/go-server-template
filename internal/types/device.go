package types

// DeviceRegisterRequest 设备注册请求
type DeviceRegisterRequest struct {
	DeviceToken   string `json:"device_token"`   // 普通推送
	ActivityToken string `json:"activity_token"` // Live Activities
	BundleID      string `json:"bundle_id" binding:"required"`
	Env           string `json:"env" binding:"required"` // dev or prod
}

// DeviceRegisterResponse 设备注册响应
type DeviceRegisterResponse struct {
}

// APNsConfigInfo APNs 配置信息
type APNsConfigInfo struct {
	TeamID   string `json:"team_id"`
	KeyID    string `json:"key_id"`
	BundleID string `json:"bundle_id"`
	HasP8Key bool   `json:"has_p8_key"`
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	HasDeviceToken bool   `json:"has_device_token"`
	DeviceToken    string `json:"device_token"` // 已遮蔽的令牌
	BundleID       string `json:"bundle_id"`
}

// DevicePushNotificationRequest 设备推送通知请求
type DevicePushNotificationRequest struct {
	Test     bool                   `json:"test"` // 是否推送到测试环境，默认生产环境
	Title    string                 `json:"title" binding:"required"`
	Body     string                 `json:"body" binding:"required"`
	Subtitle string                 `json:"subtitle"`
	Badge    int                    `json:"badge"` // 0 表示不改变角标
	Sound    string                 `json:"sound"` // "default" 或自定义声音文件名
	Data     map[string]interface{} `json:"data"`  // 自定义数据
}

// DevicePushLiveActivitiesRequest 推送实时活动请求
type DevicePushLiveActivitiesRequest struct {
	Test      bool   `json:"test"`                         // 是否推送到测试环境，默认生产环境
	Event     string `json:"event" binding:"required"`     // "start", "update", "end"
	Countdown int64  `json:"countdown" binding:"required"` // 倒计时秒数
	/*
		"countdown": 60
	*/
	ContentState   map[string]interface{} `json:"content_state" binding:"required"`   // 内容状态
	AttributesType string                 `json:"attributes_type" binding:"required"` // Activity attributes 类型名称
	/*
		"title":        "Transaction Recorded",
		"subtitle":     "New transaction on your card ending with " + card,
		"amount":       100,
		"actionButton": "View Details",
	*/
	Attributes    map[string]interface{} `json:"attributes" binding:"required"`  // Activity attributes
	AlertTitle    string                 `json:"alert_title" binding:"required"` // Alert 标题
	AlertBody     string                 `json:"alert_body" binding:"required"`  // Alert 内容
	DismissalDate *int64                 `json:"dismissal_date"`                 // 结束时间（Unix 时间戳）
}
