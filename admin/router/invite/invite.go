package invite

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/invite"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Invite invite
type Invite struct {
}

// NewInvite new invite
func NewInvite() *Invite {
	return &Invite{}
}

// List 邀请列表
// @Summary 邀请列表
// @Description 邀请列表
// @Tags invite
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminInviteListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminInviteListResponse} "成功返回"
// @Router /invites [get]
func (i *Invite) List(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminInviteListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return invite.NewInvite().List(ctx, req)
}

// Update 更新邀请
// @Summary 更新邀请
// @Description 更新邀请
// @Tags invite
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminInviteUpdateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminInviteUpdateResponse} "成功返回"
// @Router /invites [put]
func (i *Invite) Update(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminInviteUpdateRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return invite.NewInvite().Update(ctx, req)
}

// Delete 删除邀请
// @Summary 删除邀请
// @Description 删除邀请
// @Tags invite
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminInviteDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminInviteDeleteResponse} "成功返回"
// @Router /invites [delete]
func (i *Invite) Delete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminInviteDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return invite.NewInvite().Delete(ctx, req)
}
