package bomb

import (
	"context"

	"github.com/ranxx/go-server-template/app/bomb"
	"github.com/ranxx/go-server-template/internal/cache"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/shopspring/decimal"
)

// Bomb bomb
type Bomb struct {
}

// NewBomb new bomb
func NewBomb() *Bomb {
	return &Bomb{}
}

// List 获取炸弹列表（管理员）
func (b *Bomb) List(ctx context.Context, req *types.AdminBombListRequest) (*types.AdminBombListResponse, error) {
	filter := make(map[string]interface{})
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		filter["hash_id like ? or tx_id like ?"] = []interface{}{keyword, keyword}
	}
	if req.GameType != nil && req.GameType.IsValid() {
		filter["game_type = ?"] = *req.GameType
	}
	if req.PayType != nil && req.PayType.IsValid() {
		filter["pay_type = ?"] = *req.PayType
	}
	if req.HashID != nil && len(*req.HashID) > 0 {
		filter["hash_id = ?"] = *req.HashID
	}
	if len(req.UserIds) > 0 {
		filter["user_id IN ?"] = req.UserIds
	}
	if req.ActivityID != nil && *req.ActivityID > 0 {
		filter["activity_id = ?"] = *req.ActivityID
	}

	items, total, err := dao.GetBomb().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	ids := make([]string, 0, len(items))
	userIds := make([]string, 0, len(items))
	for _, v := range items {
		ids = append(ids, v.ID)
		userIds = append(userIds, v.UserID)
	}

	grads, err := dao.GetBombGrab().StatisticsTotal(ctx, ids...)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	userMap, err := cache.BatchGetUsersByIds(ctx, userIds...)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.Bomb, 0, len(items))
	for _, item := range items {
		amount := decimal.Zero
		if item.Amount != nil {
			amount = *item.Amount
		}
		pay := decimal.Zero
		if item.Pay != nil {
			pay = *item.Pay
		}
		list = append(list, &types.Bomb{
			ID:         item.ID,
			HashID:     item.HashID,
			UserID:     item.UserID,
			User:       userMap[item.UserID].ConvertSimple(),
			Amount:     amount,
			Pay:        pay,
			PayType:    item.PayType,
			Total:      item.Total,
			Grab:       grads[item.ID],
			GameType:   item.GameType,
			CreatedAt:  item.CreatedAt.Unix(),
			Link:       bomb.GenerateBombLink(item.HashID),
			TxID:       item.TxID,
			ChainType:  item.ChainType,
			CoinType:   item.CoinType,
			ActivityID: item.ActivityID,
		})
	}

	return &types.AdminBombListResponse{
		Total: total,
		Items: list,
	}, nil
}

// Delete 删除炸弹
func (b *Bomb) Delete(ctx context.Context, req *types.AdminBombDeleteRequest) (*types.AdminBombDeleteResponse, error) {
	if err := dao.GetBomb().Delete(ctx, req.Ids...); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return &types.AdminBombDeleteResponse{}, nil
}

// GrabList 获取抢炸弹记录列表（管理员）
func (b *Bomb) GrabList(ctx context.Context, req *types.AdminBombGrabRequest) (*types.AdminBombGrabResponse, error) {
	filter := make(map[string]interface{})
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		filter["bomb_id like ? or user_id like ?"] = []interface{}{keyword, keyword}
	}
	if len(req.BombIds) > 0 {
		filter["bomb_id IN ?"] = req.BombIds
	}
	if len(req.UserIds) > 0 {
		filter["user_id IN ?"] = req.UserIds
	}

	items, total, err := dao.GetBombGrab().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	userIds := make([]string, 0, len(items))
	for _, item := range items {
		userIds = append(userIds, item.UserID)
	}

	userMap, err := cache.BatchGetUsersByIds(ctx, userIds...)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.BombResultItem, 0, len(items))
	for _, item := range items {
		win := false
		if item.Win != nil {
			win = *item.Win
		}
		amount := decimal.Zero
		if item.Amount != nil {
			amount = *item.Amount
		}
		list = append(list, &types.BombResultItem{
			ID:        item.ID,
			BombID:    item.BombID,
			UserID:    item.UserID,
			User:      userMap[item.UserID].ConvertSimple(),
			Amount:    amount,
			Win:       win,
			CreatedAt: item.CreatedAt.Unix(),
		})
	}

	return &types.AdminBombGrabResponse{
		Total: total,
		Items: list,
	}, nil
}

// GrabDelete 删除抢炸弹记录
func (b *Bomb) GrabDelete(ctx context.Context, req *types.AdminBombGrabDeleteRequest) (*types.AdminBombGrabDeleteResponse, error) {
	if err := dao.GetBombGrab().Delete(ctx, req.Ids...); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return &types.AdminBombGrabDeleteResponse{}, nil
}
