package common

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/common"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Common Common
type Common struct {
}

// NewCommon new Common
func NewCommon() *Common {
	return &Common{}
}

// Avatar 获取头像列表
// @Summary 获取头像列表
// @Description 获取头像列表
// @Tags common
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.CommonAvatarListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.CommonAvatarListResponse} "成功返回"
// @Router /common/avatar [get]
func (c *Common) Avatar(ctx *gin.Context) (interface{}, error) {
	req := new(types.CommonAvatarListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := common.NewCommon().Avatar(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
