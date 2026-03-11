package game

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/game"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Game game
type Game struct {
}

// NewGame new game
func NewGame() *Game {
	return &Game{}
}

// HistoryList 游戏历史列表
// @Summary 游戏历史列表
// @Description 游戏历史列表。返回数据中 settle 字段根据游戏类型(type)返回不同结构：
// @Description
// @Description **coin (抛硬币)** - models.GameCoin:
// @Description   - select: int64 (选择方式 1:正 0:反)
// @Description   - result: int64 (结果 1:正 0:反)
// @Description   - win: bool (是否赢)
// @Description   - amount: decimal (金额)
// @Description
// @Description **turntable_single (单人转盘)** - models.GameTurntableSingle:
// @Description   - select: decimal (选择金额)
// @Description   - success_rate: int64 (成功率)
// @Description   - result: bool (结果)
// @Description
// @Description **turntable (多人转盘)** - models.GameTurntableV1:
// @Description   - winers: []string (赢家用户ID列表)
// @Description   - loser: string (输家用户ID)
// @Description   - loser_amount: decimal (输家支付金额)
// @Description
// @Description **timberman (伐木游戏)** - models.GameGameTypeTimberman:
// @Description   - match: bool (是否为匹配模式)
// @Description   - ranks: []object (排名列表，每个元素包含以下字段)
// @Description       - user_id: string (用户ID)
// @Description       - score: int64 (分数)
// @Description       - finish: int64 (完成时间,秒)
// @Description       - total_amount: decimal (赢得金额)
// @Description       - split_amount: decimal (支付金额)
// @Tags game
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminGameHistoryListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminGameHistoryListResponse} "成功返回，其中 items[].settle 参考上述不同游戏类型的结构定义"
// @Router /games/history [get]
func (g *Game) HistoryList(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminGameHistoryListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return game.NewGame().HistoryList(ctx, req)
}

// HistoryDelete 删除游戏历史
// @Summary 删除游戏历史
// @Description 删除游戏历史
// @Tags game
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminGameHistoryDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminGameHistoryDeleteResponse} "成功返回"
// @Router /games/history [delete]
func (g *Game) HistoryDelete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminGameHistoryDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return game.NewGame().HistoryDelete(ctx, req)
}
