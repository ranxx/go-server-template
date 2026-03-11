package activity

import (
	"context"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Activity 活动服务
type Activity struct {
}

// NewActivity 创建活动服务
func NewActivity() *Activity {
	return &Activity{}
}

// List 获取活动列表
func (a *Activity) List(ctx context.Context, uid string, req *types.ActivityListRequest) (*types.ActivityListResponse, error) {
	filter := make(map[string]any)
	filter["user_id"] = uid
	if req.Type != nil && req.Type.IsValid() {
		filter["type"] = *req.Type
	}
	if req.GameType != nil && req.GameType.IsValid() {
		filter["game_type"] = *req.GameType
	}

	total, items, err := dao.GetActivity().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	resp := &types.ActivityListResponse{
		Total: total,
		Items: make([]*types.Activity, 0, len(items)),
	}

	for _, v := range items {
		item := &types.Activity{
			ID:      v.ID,
			Type:    v.Type,
			Score:   v.Score,
			Balance: v.Balance,
			// Item: v.Item,
			ItemID:    v.ItemID,
			GameType:  v.GameType,
			CreatedAt: v.CreatedAt.Unix(),
		}
		resp.Items = append(resp.Items, item)
	}

	return resp, nil
}
