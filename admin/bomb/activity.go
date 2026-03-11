package bomb

import (
	"context"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// ListActivity 获取炸弹活动列表
func (b *Bomb) ListActivity(ctx context.Context, req *types.BombActivityListRequest) (*types.BombActivityListResponse, error) {
	filter := make(map[string]any)

	if req.Ids != nil && len(*req.Ids) > 0 {
		filter["id in ?"] = *req.Ids
	}

	items, total, err := dao.GetBombActivity().List(ctx, filter, req.Page, req.PageSize, "")
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.BombActivity, 0, len(items))
	for _, item := range items {
		list = append(list, &types.BombActivity{
			ID:              item.ID,
			Name:            item.Name,
			Enabled:         item.Enabled,
			UserIds:         item.UserIds,
			Total:           item.Total,
			Amount:          item.Amount,
			Limit:           item.Limit,
			Period:          item.Period,
			StartAt:         item.StartAt,
			EndAt:           item.EndAt,
			IntervalSeconds: item.IntervalSeconds,
		})
	}

	return &types.BombActivityListResponse{
		Total: total,
		Items: list,
	}, nil
}

// CreateActivity 创建炸弹活动
func (b *Bomb) CreateActivity(ctx context.Context, req *types.BombActivityCreateRequest) (interface{}, error) {
	activity := &models.BombActivity{
		Name:    req.Name,
		Enabled: req.Enabled,
		UserIds: req.UserIds,
		Total:   req.Total,
		Amount:  req.Amount,
		Limit:   req.Limit,
		Period:  req.Period,
		StartAt: req.StartAt,
		EndAt:   req.EndAt,
	}

	err := dao.GetBombActivity().Create(ctx, activity)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return nil, nil
}

// UpdateActivity 更新炸弹活动
func (b *Bomb) UpdateActivity(ctx context.Context, id int64, req *types.BombActivityUpdateRequest) (interface{}, error) {
	activity, err := dao.GetBombActivity().Get(ctx, id)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	if req.Name != nil {
		activity.Name = *req.Name
	}
	if req.Enabled != nil {
		activity.Enabled = *req.Enabled
	}
	if req.UserIds != nil {
		activity.UserIds = *req.UserIds
	}
	if req.Total != nil {
		activity.Total = *req.Total
	}
	if req.Amount != nil {
		activity.Amount = *req.Amount
	}
	if req.Limit != nil {
		activity.Limit = *req.Limit
	}
	if req.Period != nil {
		activity.Period = *req.Period
	}
	if req.StartAt != nil {
		activity.StartAt = *req.StartAt
	}
	if req.EndAt != nil {
		activity.EndAt = *req.EndAt
	}

	err = dao.GetBombActivity().Update(ctx, activity)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return nil, nil
}

// DeleteActivity 删除炸弹活动
func (b *Bomb) DeleteActivity(ctx context.Context, req *types.BombActivityDeleteRequest) (interface{}, error) {
	err := dao.GetBombActivity().Delete(ctx, req.Ids...)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return nil, nil
}
