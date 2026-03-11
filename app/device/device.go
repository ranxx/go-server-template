package device

import (
	"context"
	"fmt"
	"time"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/apple"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Device 设备逻辑
type Device struct {
}

// NewDevice 创建设备逻辑实例
func NewDevice() *Device {
	return &Device{}
}

// Register 设备注册
func (d *Device) Register(ctx context.Context, uid string, req *types.DeviceRegisterRequest) (*types.DeviceRegisterResponse, error) {
	user, err := middleware.GetUserItemFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	updates := map[string]any{
		"apple_bundle_id": req.BundleID,
	}
	if req.DeviceToken != "" {
		updates["apple_device_token"] = req.DeviceToken
	}
	if req.ActivityToken != "" {
		updates["apple_activity_token"] = req.ActivityToken
	}

	if err := dao.GetUser().Update(ctx, uid, user.Version, updates); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.DeviceRegisterResponse{}, nil
}

// PushNotification 推送锁屏通知
func (d *Device) PushNotification(ctx context.Context, uid string, req *types.DevicePushNotificationRequest) error {
	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	if user.AppleDeviceToken == "" {
		err = errors.NewErrCode(errors.ErrBadRequest, "user not registered device token")
		log.Logrus().Errorln(err)
		return err
	}

	// 检查设备令牌类型
	tokenLen := len(user.AppleDeviceToken)
	if tokenLen != 64 {
		err = fmt.Errorf("普通推送需要Device Token（长度64字符），当前令牌长度: %d", tokenLen)
		log.Logrus().Errorln(err)
		return err
	}

	// 创建 APNs 服务（默认使用生产环境）
	// 注意：如需支持环境切换，应在请求中添加 env 参数或在配置中添加环境配置
	apnsService, err := apple.NewAPNsService(!req.Test)
	if err != nil {
		log.Logrus().Errorln("创建APNs服务失败:", err)
		return err
	}

	cfg := config.GetConfig().Apple

	// 构建推送内容
	body := req.Body
	if body == "" {
		body = req.Title
	}

	// 构建推送负载
	payload := apple.TestPayload{
		Alert: apple.TestAlert{
			Title:    req.Title,
			Body:     body,
			Subtitle: req.Subtitle,
		},
	}

	// 设置角标（如果指定）
	if req.Badge > 0 {
		payload.Badge = req.Badge
	}

	// 设置声音（默认为 "default"）
	if req.Sound != "" {
		payload.Sound = req.Sound
	} else {
		payload.Sound = "default"
	}

	// 确定使用的 Bundle ID
	bundleID := user.AppleBundleID
	if bundleID == "" {
		bundleID = cfg.BundleID
		log.Logrus().Warnf("用户 %s 没有保存 Bundle ID，使用默认配置: %s", uid, bundleID)
	}

	log.Logrus().Infof("发送推送通知 - 用户ID: %s, Bundle ID: %s, Title: %s", uid, bundleID, req.Title)

	// 发送推送
	err = apnsService.SendTestPushWithTopic(user.AppleDeviceToken, bundleID, payload)
	if err != nil {
		log.Logrus().Errorln("发送推送失败:", err)
		return err
	}

	log.Logrus().Infof("推送通知发送成功，用户ID: %s", uid)
	return nil
}

// PushLiveActivities 实时活动推送
func (d *Device) PushLiveActivities(ctx context.Context, uid string, req *types.DevicePushLiveActivitiesRequest) error {
	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	// 检查是否注册了 Live Activity Token
	if user.AppleActivityToken == "" {
		err = errors.NewErrCode(errors.ErrBadRequest, "user not registered live activity token")
		log.Logrus().Errorln(err)
		return err
	}

	// 检查令牌类型
	tokenLen := len(user.AppleActivityToken)
	if tokenLen != 256 {
		log.Logrus().Warnf("⚠️ Live Activity Token 长度异常: 期望256字符，实际%d字符", tokenLen)
		log.Logrus().Warn("这可能不是有效的 Live Activity Token，推送可能失败")
		log.Logrus().Info("💡 请确保:")
		log.Logrus().Info("1. 在 iOS 应用中通过 Activity.pushTokenUpdates 获取 token")
		log.Logrus().Info("2. Live Activity 在设备上处于活跃状态")
		log.Logrus().Info("3. Token 是从 Activity.pushTokenUpdates 而不是 UNUserNotificationCenter 获取的")
		// 继续执行，但警告用户
	}

	// 创建 APNs 服务（默认使用生产环境）
	apnsService, err := apple.NewAPNsService(!req.Test)
	if err != nil {
		log.Logrus().Errorln("创建APNs服务失败:", err)
		return err
	}

	cfg := config.GetConfig().Apple

	// 设置默认值
	event := req.Event
	if event == "" {
		event = "update" // 默认使用 update 事件
	}

	attributesType := req.AttributesType
	if attributesType == "" {
		attributesType = "AxelActivityAttributes"
	}

	// 构建 Live Activities 负载
	livePayload := apple.LiveActivitiesPayload{
		Timestamp:      time.Now().Unix(),
		Event:          event,
		ContentState:   req.ContentState,
		AttributesType: attributesType,
		Attributes:     req.Attributes,
	}

	// 添加 Alert（如果提供）
	if req.AlertTitle != "" || req.AlertBody != "" {
		livePayload.Alert = map[string]any{
			"title": req.AlertTitle,
			"body":  req.AlertBody,
		}
	}

	// 设置结束时间
	if req.DismissalDate != nil {
		livePayload.DismissalDate = req.DismissalDate
	} else if req.Countdown > 0 {
		// 如果提供了倒计时，计算结束时间
		dismissalTime := time.Now().Unix() + req.Countdown
		livePayload.DismissalDate = &dismissalTime
	}

	// 确定使用的 Bundle ID
	bundleID := user.AppleBundleID
	if bundleID == "" {
		bundleID = cfg.BundleID
		log.Logrus().Warnf("用户 %s 没有保存 Bundle ID，使用默认配置: %s", uid, bundleID)
	}

	// Live Activities 需要特殊的 topic 格式
	liveActivityTopic := fmt.Sprintf("%s.push-type.liveactivity", bundleID)

	log.Logrus().Infof("发送 Live Activities 推送 - 用户ID: %s, Bundle ID: %s, Event: %s", uid, bundleID, event)

	// 发送推送
	err = apnsService.SendLiveActivitiesPushWithTopic(user.AppleActivityToken, liveActivityTopic, livePayload)
	if err != nil {
		log.Logrus().Errorln("发送 Live Activities 推送失败:", err)
		return err
	}

	log.Logrus().Infof("Live Activities 推送发送成功，用户ID: %s", uid)
	return nil
}
