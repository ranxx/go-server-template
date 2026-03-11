package bomb

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/bomb"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Bomb bomb
type Bomb struct {
}

// NewBomb new bomb
func NewBomb() *Bomb {
	return &Bomb{}
}

// List 炸弹列表
// @Summary 炸弹列表
// @Description 炸弹列表
// @Tags bomb
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminBombListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminBombListResponse} "成功返回"
// @Router /bombs [get]
func (b *Bomb) List(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminBombListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().List(ctx, req)
}

// Delete 删除炸弹
// @Summary 删除炸弹
// @Description 删除炸弹
// @Tags bomb
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminBombDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminBombDeleteResponse} "成功返回"
// @Router /bombs [delete]
func (b *Bomb) Delete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminBombDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().Delete(ctx, req)
}

// GrabList 抢炸弹列表
// @Summary 抢炸弹列表
// @Description 抢炸弹列表
// @Tags bomb
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminBombGrabRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminBombGrabResponse} "成功返回"
// @Router /bombs/grabs [get]
func (b *Bomb) GrabList(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminBombGrabRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().GrabList(ctx, req)
}

// GrabDelete 删除抢炸弹记录
// @Summary 删除抢炸弹记录
// @Description 删除抢炸弹记录
// @Tags bomb
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminBombGrabDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminBombGrabDeleteResponse} "成功返回"
// @Router /bombs/grabs [delete]
func (b *Bomb) GrabDelete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminBombGrabDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().GrabDelete(ctx, req)
}
