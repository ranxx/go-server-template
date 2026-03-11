package activity

import (
	"context"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Activity activity
type Activity struct {
}

// NewActivity new activity
func NewActivity() *Activity {
	return &Activity{}
}

// List list activities
func (a *Activity) List(ctx context.Context, req *types.AdminActivityListRequest) (*types.AdminActivityListResponse, error) {
	filter := make(map[string]interface{})
	if len(req.Types) > 0 {
		filter["type in ?"] = req.Types
	}
	if len(req.GameTypes) > 0 {
		filter["game_type in ?"] = req.GameTypes
	}
	if len(req.ItemIds) > 0 {
		filter["item_id in ?"] = req.ItemIds
	}
	if len(req.UserIds) > 0 {
		filter["user_id in ?"] = req.UserIds
	}

	total, items, err := dao.GetActivity().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.Activity, 0, len(items))
	for _, item := range items {
		list = append(list, &types.Activity{
			ID:        item.ID,
			Type:      item.Type,
			UserID:    item.UserID,
			Score:     item.Score,
			ItemID:    item.ItemID,
			Balance:   item.Balance,
			GameType:  item.GameType,
			CreatedAt: item.CreatedAt.Unix(),
		})
	}

	return &types.AdminActivityListResponse{
		Total: total,
		Items: list,
	}, nil
}

// Delete delete activities
func (a *Activity) Delete(ctx context.Context, req *types.AdminActivityDeleteRequest) (*types.AdminActivityDeleteResponse, error) {
	if err := dao.GetActivity().Delete(ctx, req.Ids...); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.AdminActivityDeleteResponse{}, nil
}
