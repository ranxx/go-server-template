package activity

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/activity"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Activity handler
type Activity struct {
}

// NewActivity new Activity handler
func NewActivity() *Activity {
	return &Activity{}
}

// List 获取活动列表
// @Summary 获取活动列表
// @Description 获取活动列表
// @Tags activity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.ActivityListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.ActivityListResponse} "成功返回"
// @Router /activities [get]
func (a *Activity) List(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.ActivityListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	resp, err := activity.NewActivity().List(ctx, uid, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
