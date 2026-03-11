package setting

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/setting"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Setting setting
type Setting struct {
}

// NewSetting new setting
func NewSetting() *Setting {
	return &Setting{}
}

// Get 获取设置
// @Summary 获取设置
// @Description 获取设置
// @Tags settings
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} errors.Response{data=types.SettingResponse} "成功返回"
// @Router /settings [get]
func (s *Setting) Get(ctx *gin.Context) (interface{}, error) {
	req := new(types.SettingRequest)
	resp, err := setting.NewSetting().Get(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// UpdateNewUserDays 更新新用户天数设置
// @Summary 更新新用户天数设置
// @Description 更新新用户天数设置
// @Tags settings
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.SettingNewUserDaysRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.SettingNewUserDaysResponse} "成功返回"
// @Router /settings/new_user_days [put]
func (s *Setting) UpdateNewUserDays(ctx *gin.Context) (interface{}, error) {
	req := new(types.SettingNewUserDaysRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := setting.NewSetting().UpdateNewUserDays(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
