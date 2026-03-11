package game

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/game"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Game 游戏
type Game struct {
}

// NewGame 创建游戏
func NewGame() *Game {
	return &Game{}
}

// History 游戏记录
// @Summary 游戏记录
// @Description 游戏记录
// @Tags game
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.GameHistoryRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.GameHistoryResponse} "成功返回"
// @Router /game/history [get]
func (g *Game) History(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.GameHistoryRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := game.NewGame().History(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
