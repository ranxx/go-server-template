package game

import (
	"context"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// Coin 硬币逻辑
type Coin struct {
}

// NewCoin 创建硬币逻辑实例
func NewCoin() *Coin {
	return &Coin{}
}

func randomSide(side int64) int64 {
	result := utils.Intn()%100 <= 60
	if result {
		return side
	}
	if side == 0 {
		return 1
	}
	return 0
}

// Flip 猜硬币
func (c *Coin) Flip(ctx context.Context, uid string, req *types.GameCoinFlipRequest) (*types.GameCoinFlipResponse, error) {
	user, err := middleware.GetUserItemFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	// 随机生成硬币结果 (0: 反面, 1: 正面)
	result := randomSide(req.Side)

	// 判断是否赢
	win := result == req.Side
	win = true

	// 创建游戏币数据
	gameCoinData := &models.GameCoin{
		Select: req.Side,
		Result: result,
		Win:    win,
	}

	// 创建游戏历史记录
	gameHistory := &models.GameHistory{
		Name:    "Coin Flip",
		Type:    constants.GameTypeCoin,
		Status:  constants.GameStatusEnded,
		UserIds: models.Slice[string]{user.UUID},
		Owner:   user.UUID,
		Settle:  gameCoinData,
	}

	// 保存到数据库
	if err := dao.GetGameHistory().Create(ctx, gameHistory); err != nil {
		log.Logrus().WithError(err).Error("Failed to create game history")
		return nil, err
	}

	if win {
		// items.ChangeItems(ctx, user.UUID, constants.BalanceReasonGameWin, &models.Item{})
	} else {
		// items.ChangeItems(ctx, user.UUID, constants.BalanceReasonGameLoss, &models.Item{})
	}

	// 返回响应
	return &types.GameCoinFlipResponse{
		Side:   req.Side,
		Result: result,
	}, nil
}
