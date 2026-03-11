package apple

import (
	"encoding/json"
	"fmt"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/sideshow/apns2"
	"github.com/sideshow/apns2/token"
)

// APNsService Apple Push Notifications Service
type APNsService struct {
	client   *apns2.Client
	bundleID string
}

// NewAPNsService 创建新的 APNs 服务实例
func NewAPNsService(isProduction bool) (*APNsService, error) {
	cfg := config.GetConfig().Apple

	log.Logrus().Infof("初始化 APNs 服务 - 生产环境: %v, TeamID: %s, KeyID: %s, BundleID: %s",
		isProduction, cfg.TeamID, cfg.KeyID, cfg.BundleID)

	// 验证配置完整性
	if cfg.P8Key == "" {
		return nil, fmt.Errorf("P8 密钥未配置")
	}
	if cfg.KeyID == "" {
		return nil, fmt.Errorf("KeyID 未配置")
	}
	if cfg.TeamID == "" {
		return nil, fmt.Errorf("TeamID 未配置")
	}
	if cfg.BundleID == "" {
		return nil, fmt.Errorf("BundleID 未配置")
	}

	// 从 P8 密钥字符串创建认证密钥
	authKey, err := token.AuthKeyFromBytes([]byte(cfg.P8Key))
	if err != nil {
		log.Logrus().Errorln("创建认证密钥失败:", err)
		return nil, fmt.Errorf("failed to create auth key from p8: %v", err)
	}

	// 创建认证令牌
	authToken := &token.Token{
		AuthKey: authKey,
		KeyID:   cfg.KeyID,
		TeamID:  cfg.TeamID,
	}

	var client *apns2.Client
	if isProduction {
		client = apns2.NewTokenClient(authToken).Production()
		log.Logrus().Info("使用 APNs 生产环境")
	} else {
		client = apns2.NewTokenClient(authToken).Development()
		log.Logrus().Info("使用 APNs 开发环境")
	}

	return &APNsService{
		client:   client,
		bundleID: cfg.BundleID,
	}, nil
}

// LiveActivitiesPayload Live Activities 推送负载结构
type LiveActivitiesPayload struct {
	Timestamp      int64                  `json:"timestamp"`
	Event          string                 `json:"event"` // "start", "update", "end"
	ContentState   map[string]interface{} `json:"content-state"`
	AttributesType string                 `json:"attributes-type"`          // Activity attributes类型名称
	Attributes     map[string]interface{} `json:"attributes"`               // Activity attributes
	Alert          interface{}            `json:"alert,omitempty"`          // 可选的alert
	DismissalDate  *int64                 `json:"dismissal-date,omitempty"` // 结束活动时使用
}

// TestPayload 测试推送负载结构
type TestPayload struct {
	Alert TestAlert `json:"alert"`
	Badge int       `json:"badge,omitempty"`
	Sound string    `json:"sound,omitempty"`
}

// TestAlert 测试推送警报结构
type TestAlert struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Subtitle string `json:"subtitle,omitempty"`
}

// SendLiveActivitiesPush 发送 Live Activities 推送
func (s *APNsService) SendLiveActivitiesPush(deviceToken string, payload LiveActivitiesPayload) error {
	return s.SendLiveActivitiesPushWithTopic(deviceToken, s.bundleID, payload)
}

// SendLiveActivitiesPushWithTopic 发送 Live Activities 推送（指定Topic）
func (s *APNsService) SendLiveActivitiesPushWithTopic(deviceToken, topic string, payload LiveActivitiesPayload) error {
	log.Logrus().Infof("准备发送 Live Activities 推送 - Live Activity Token: %s..., Topic: %s", maskToken(deviceToken), topic)

	// // 验证Live Activity Token格式（应该是256字符）
	// if len(deviceToken) != 256 {
	// 	return fmt.Errorf("Live Activity Token长度不正确，期望256字符，实际%d字符", len(deviceToken))
	// }

	// 根据Apple官方文档构建Live Activities推送负载
	// 参考: https://developer.apple.com/documentation/activitykit/starting-and-updating-live-activities-with-activitykit-push-notifications
	aps := map[string]interface{}{
		"timestamp":     payload.Timestamp,
		"event":         payload.Event,
		"content-state": payload.ContentState,
	}

	// 添加attributes-type和attributes字段
	if payload.AttributesType != "" {
		aps["attributes-type"] = payload.AttributesType
	}
	if payload.Attributes != nil {
		aps["attributes"] = payload.Attributes
	}

	// 只有在alert不为nil时才添加
	if payload.Alert != nil {
		aps["alert"] = payload.Alert
	}

	// 只有在DismissalDate不为nil时才添加
	if payload.DismissalDate != nil {
		aps["dismissal-date"] = *payload.DismissalDate
	}

	payloadData := map[string]interface{}{
		"aps": aps,
	}

	payloadJSON, err := json.Marshal(payloadData)
	if err != nil {
		log.Logrus().Errorln("JSON 序列化失败:", err)
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	log.Logrus().Infof("Live Activities 推送负载: %s", string(payloadJSON))

	// 创建通知
	notification := &apns2.Notification{
		DeviceToken: deviceToken,
		Topic:       topic,
		Payload:     payloadJSON,
		PushType:    apns2.PushTypeLiveActivity,
	}

	// 发送推送 (apns2.Client 内部处理 JWT Token)
	response, err := s.client.Push(notification)
	if err != nil {
		log.Logrus().Errorln("Live Activities 推送发送失败:", err)
		return fmt.Errorf("push failed: %v", err)
	}

	if !response.Sent() {
		log.Logrus().Errorf("Live Activities 推送未成功发送 - Reason: %s, Status: %d, ApnsID: %s", response.Reason, response.StatusCode, response.ApnsID)

		// 根据错误类型提供详细的解决建议
		switch response.Reason {
		case "DeviceTokenNotForTopic":
			return fmt.Errorf("Live Activity Token与Topic (%s) 不匹配。可能原因：1) 使用了普通Device Token而不是Live Activity Token；2) Topic格式不正确（应该是 bundle-id.push-type.liveactivity）；3) 推送环境不匹配；4) Live Activity未在设备上激活", topic)
		case "BadDeviceToken":
			return fmt.Errorf("无效的Live Activity Token。Token可能已过期、格式错误或Live Activity已结束")
		case "InvalidProviderToken":
			return fmt.Errorf("无效的提供商令牌。请检查 P8 密钥、Key ID 和 Team ID 配置是否正确")
		case "TopicDisallowed":
			return fmt.Errorf("Topic (%s) 不被允许。请检查：1) Bundle ID是否正确；2) Live Activities是否在应用中启用；3) Topic格式是否正确", topic)
		case "PayloadTooLarge":
			return fmt.Errorf("推送负载过大。Live Activities推送负载不能超过4KB")
		case "MissingTopic":
			return fmt.Errorf("缺少Topic。Live Activities必须指定正确的Topic")
		default:
			return fmt.Errorf("Live Activities 推送失败: %s (status: %d)", response.Reason, response.StatusCode)
		}
	}

	log.Logrus().Infof("Live Activities push sent successfully: %s", response.ApnsID)
	return nil
}

// maskToken 遮蔽令牌的敏感部分，用于日志记录
func maskToken(token string) string {
	if token == "" {
		return ""
	}
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "****" + token[len(token)-4:]
}

// SendTestPush 发送测试推送
func (s *APNsService) SendTestPush(deviceToken string, payload TestPayload) error {
	return s.SendTestPushWithTopic(deviceToken, s.bundleID, payload)
}

// SendTestPushWithTopic 发送测试推送(指定Topic)
func (s *APNsService) SendTestPushWithTopic(deviceToken, topic string, payload TestPayload) error {
	log.Logrus().Infof("准备发送测试推送 - Device Token: %s..., Topic: %s", maskToken(deviceToken), topic)

	// 验证 Device Token 格式(应该是64个十六进制字符)
	if len(deviceToken) != 64 {
		return fmt.Errorf("Device Token 长度不正确,期望64字符(32字节十六进制),实际%d字符。请检查 token 是否正确", len(deviceToken))
	}

	// 构建推送负载
	payloadData := map[string]interface{}{
		"aps": payload,
	}

	payloadJSON, err := json.Marshal(payloadData)
	if err != nil {
		log.Logrus().Errorln("JSON 序列化失败:", err)
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	log.Logrus().Infof("测试推送负载: %s", string(payloadJSON))

	// 创建通知
	notification := &apns2.Notification{
		DeviceToken: deviceToken,
		Topic:       topic,
		Payload:     payloadJSON,
		PushType:    apns2.PushTypeAlert,
	}

	// 发送推送 (apns2.Client 内部处理 JWT Token)
	response, err := s.client.Push(notification)
	if err != nil {
		log.Logrus().Errorln("测试推送发送失败:", err)
		return fmt.Errorf("push failed: %v", err)
	}

	if !response.Sent() {
		log.Logrus().Errorf("测试推送未成功发送 - Reason: %s, Status: %d, ApnsID: %s", response.Reason, response.StatusCode, response.ApnsID)

		// 根据错误类型提供详细的解决建议
		switch response.Reason {
		case "DeviceTokenNotForTopic":
			return fmt.Errorf("设备令牌与 Bundle ID (%s) 不匹配。可能原因：1) 设备令牌来自不同的应用；2) 推送环境不匹配（开发环境的令牌发送到生产环境或相反）；3) Bundle ID 配置错误", topic)
		case "BadDeviceToken":
			return fmt.Errorf("无效的设备令牌(长度: %d)。常见原因:1) Device Token 已过期或被撤销;2) Token 格式错误(应为64个十六进制字符);3) 推送环境不匹配(开发环境的 token 发送到生产环境或相反);4) Bundle ID 不匹配", len(deviceToken))
		case "InvalidProviderToken":
			return fmt.Errorf("无效的提供商令牌。请检查 P8 密钥、Key ID 和 Team ID 配置是否正确")
		case "TopicDisallowed":
			return fmt.Errorf("Topic (%s) 不被允许。请检查 Bundle ID 是否正确配置", topic)
		default:
			return fmt.Errorf("测试推送失败: %s (status: %d)", response.Reason, response.StatusCode)
		}
	}

	log.Logrus().Infof("Test push sent successfully: %s", response.ApnsID)
	return nil
}

// ValidateConfiguration 验证 APNs 配置
func (s *APNsService) ValidateConfiguration(deviceToken, bundleID string) error {
	log.Logrus().Infof("验证 APNs 配置 - Token: %s, Bundle ID: %s", maskToken(deviceToken), bundleID)

	// 基本参数验证
	if deviceToken == "" {
		return fmt.Errorf("设备令牌不能为空")
	}

	if bundleID == "" {
		return fmt.Errorf("Bundle ID 不能为空")
	}

	// 验证设备令牌格式
	// tokenLen := len(deviceToken)
	// if tokenLen == 64 {
	// 	log.Logrus().Info("检测到普通Device Token（64字符），适用于普通推送")
	// } else if tokenLen == 256 {
	// 	log.Logrus().Info("检测到Live Activity Token（256字符），适用于Live Activities推送")
	// } else {
	// 	return fmt.Errorf("设备令牌长度不正确，期望64字符（Device Token）或256字符（Live Activity Token），实际%d字符", tokenLen)
	// }

	// 验证 Bundle ID 格式
	if len(bundleID) < 3 || !contains(bundleID, ".") {
		return fmt.Errorf("Bundle ID 格式可能不正确: %s", bundleID)
	}

	log.Logrus().Infof("配置验证通过 - Bundle ID: %s, Token 长度: %d", bundleID, len(deviceToken))
	return nil
}

// contains 简单的字符串包含检查
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (len(substr) == 0 || s[len(s)-len(substr):] == substr ||
		len(s) > len(substr) && (s[:len(substr)] == substr || stringContains(s, substr)))
}

// stringContains 检查字符串是否包含子字符串
func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
