package device

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/device"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Device 设备路由
type Device struct {
}

// NewDevice 创建设备路由实例
func NewDevice() *Device {
	return &Device{}
}

// Register 设备注册
// @Summary 设备注册
// @Description 用户设备令牌注册
// @Tags device
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.DeviceRegisterRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.DeviceRegisterResponse} "成功返回"
// @Router /device/register [post]
func (d *Device) Register(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.DeviceRegisterRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := device.NewDevice().Register(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// PushNotification 推送锁屏通知
// @Summary 推送锁屏通知
// @Description 向用户发送 Apple 锁屏推送通知
// @Tags device
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.DevicePushNotificationRequest true "请求参数"
// @Success 200 {object} errors.Response "成功返回"
// @Router /device/push [post]
func (d *Device) PushNotification(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.DevicePushNotificationRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	err = device.NewDevice().PushNotification(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return gin.H{"message": "推送通知发送成功"}, nil
}

// PushLiveActivities 推送 Live Activities
// @Summary 推送 Live Activities
// @Description 向用户发送 Apple Live Activities 推送通知
// @Tags device
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.DevicePushLiveActivitiesRequest true "请求参数"
// @Success 200 {object} errors.Response "成功返回"
// @Router /device/live [post]
func (d *Device) PushLiveActivities(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.DevicePushLiveActivitiesRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	err = device.NewDevice().PushLiveActivities(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return gin.H{"message": "Live Activities 推送发送成功"}, nil
}
