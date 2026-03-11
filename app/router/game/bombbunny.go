package game

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/game"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// BombBunny 炸弹兔
type BombBunny struct {
}

// NewBombBunny 创建炸弹兔
func NewBombBunny() *BombBunny {
	return &BombBunny{}
}

// Start 开始炸弹兔游戏
// @Summary 开始炸弹兔游戏
// @Description 开始炸弹兔游戏
// @Tags game/bombbunny
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.GameBombBunnyRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.GameBombBunnyResponse} "成功返回"
// @Router /game/bombbunny/start [post]
func (b *BombBunny) Start(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.GameBombBunnyRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := game.NewBombBunny().Start(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Config 获取炸弹兔配置
// @Summary 获取炸弹兔配置
// @Description 获取炸弹兔配置
// @Tags game/bombbunny
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.GameBombBunnyConfigRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.GameBombBunnyConfigResponse} "成功返回"
// @Router /game/bombbunny/config [get]
func (b *BombBunny) Config(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.GameBombBunnyConfigRequest)

	resp, err := game.NewBombBunny().Config(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Result 提交炸弹兔结果
// @Summary 提交炸弹兔结果
// @Description 提交炸弹兔结果
// @Tags game/bombbunny
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.GameBombBunnyResultRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.GameBombBunnyResultResponse} "成功返回"
// @Router /game/bombbunny/result [post]
func (b *BombBunny) Result(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.GameBombBunnyResultRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := game.NewBombBunny().Result(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
