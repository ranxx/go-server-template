package bomb

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/bomb"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// ActivityList 炸弹活动列表
// @Summary 炸弹活动列表
// @Description 炸弹活动列表
// @Tags bomb-activity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.BombActivityListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.BombActivityListResponse} "成功返回"
// @Router /bombs/activities [get]
func (b *Bomb) ActivityList(ctx *gin.Context) (interface{}, error) {
	req := new(types.BombActivityListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().ListActivity(ctx, req)
}

// ActivityCreate 创建炸弹活动
// @Summary 创建炸弹活动
// @Description 创建炸弹活动
// @Tags bomb-activity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.BombActivityCreateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=string} "成功返回"
// @Router /bombs/activities [post]
func (b *Bomb) ActivityCreate(ctx *gin.Context) (interface{}, error) {
	req := new(types.BombActivityCreateRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().CreateActivity(ctx, req)
}

// ActivityUpdate 更新炸弹活动
// @Summary 更新炸弹活动
// @Description 更新炸弹活动
// @Tags bomb-activity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int64 true "活动ID"
// @Param body body types.BombActivityUpdateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=string} "成功返回"
// @Router /bombs/activities/{id} [put]
func (b *Bomb) ActivityUpdate(ctx *gin.Context) (interface{}, error) {
	idStr := ctx.Param("id")
	if idStr == "" {
		return nil, errors.NewErrCode(errors.ErrBadRequest, "id is required")
	}
	id, _ := strconv.ParseInt(idStr, 10, 64)
	req := new(types.BombActivityUpdateRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().UpdateActivity(ctx, id, req)
}

// ActivityDelete 删除炸弹活动
// @Summary 删除炸弹活动
// @Description 删除炸弹活动
// @Tags bomb-activity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.BombActivityDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=string} "成功返回"
// @Router /bombs/activities [delete]
func (b *Bomb) ActivityDelete(ctx *gin.Context) (interface{}, error) {
	req := new(types.BombActivityDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return bomb.NewBomb().DeleteActivity(ctx, req)
}
