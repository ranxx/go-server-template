package activity

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/activity"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Activity activity
type Activity struct {
}

// NewActivity new activity
func NewActivity() *Activity {
	return &Activity{}
}

// List 活动列表
// @Summary 活动列表
// @Description 活动列表
// @Tags activity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminActivityListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminActivityListResponse} "成功返回"
// @Router /activities [get]
func (a *Activity) List(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminActivityListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := activity.NewActivity().List(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Delete 删除活动
// @Summary 删除活动
// @Description 删除活动
// @Tags activity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminActivityDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminActivityDeleteResponse} "成功返回"
// @Router /activities [delete]
func (a *Activity) Delete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminActivityDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := activity.NewActivity().Delete(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
