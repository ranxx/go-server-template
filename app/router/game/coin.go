package game

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/game"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Coin coin
type Coin struct {
}

// NewCoin new coin
func NewCoin() *Coin {
	return &Coin{}
}

// Flip 猜硬币
// @Summary 猜硬币
// @Description 猜硬币
// @Tags game/coin
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.GameCoinFlipRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.GameCoinFlipResponse} "成功返回"
// @Router /game/coin/flip [post]
func (c *Coin) Flip(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.GameCoinFlipRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := game.NewCoin().Flip(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Summery 游戏总结
// @Summary 游戏总结
// @Description 游戏总结
// @Tags game/coin
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.GameSummeryRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.GameSummeryResponse} "成功返回"
// @Router /game/coin/summery [get]
func (c *Coin) Summery(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.GameSummeryRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := game.NewCoin().Summery(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
