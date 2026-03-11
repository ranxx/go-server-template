package game

import (
	"context"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/types"
)

// Summery 游戏总结逻辑
func (c *Coin) Summery(ctx context.Context, uid string, req *types.GameSummeryRequest) (*types.GameSummeryResponse, error) {
	totalWin, err := dao.GetItemsHistory().SumChangeByUserIDAndReason(ctx, uid,
		[]constants.Item{constants.ItemDiamond},
		constants.BalanceReasonGameWin,
		constants.BalanceReasonBombGrab)
	if err != nil {
		return nil, err
	}

	return &types.GameSummeryResponse{
		Balance: totalWin,
	}, nil
}
