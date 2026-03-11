package game

import (
	"context"

	"github.com/ranxx/go-server-template/internal/cache"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/models"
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

func convertHistoryToTypes(item *models.GameHistory) *types.GameHistoryItem {
	users := make([]*models.UserSimple, 0, 10)
	if item.UserIds != nil {
		for _, uid := range item.UserIds {
			users = append(users, &models.UserSimple{ID: uid})
		}
	}

	return &types.GameHistoryItem{
		ID:        item.ID,
		Name:      item.Name,
		Type:      item.Type,
		Owner:     &models.UserSimple{ID: item.Owner},
		Users:     users,
		Status:    item.Status,
		CreatedAt: item.CreatedAt.Unix(),
		Settle:    item.Settle,
	}
}

// History 游戏记录
func (g *Game) History(ctx context.Context, uid string, req *types.GameHistoryRequest) (*types.GameHistoryResponse, error) {
	total, items, err := dao.GetGameHistory().ListByUserID(ctx, uid, req.Page, req.Size)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	resp := &types.GameHistoryResponse{
		Total: total,
	}

	userIds := make([]string, 0, 10)
	userIDExistsgo := map[string]struct{}{}
	for _, v := range items {
		resp.Items = append(resp.Items, convertHistoryToTypes(v))

		for _, uid := range v.UserIds {
			if _, ok := userIDExistsgo[uid]; !ok {
				userIDExistsgo[uid] = struct{}{}
				userIds = append(userIds, uid)
			}
		}
	}

	users, err := cache.BatchGetUsersByIds(ctx, userIds...)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	userMap := map[string]*models.User{}
	for _, v := range users {
		userMap[v.GetID()] = v
	}

	for _, v := range resp.Items {
		if v.Owner != nil {
			if u, ok := userMap[v.Owner.ID]; ok {
				v.Owner = u.ConvertSimple()
			}
		}
		for i, u := range v.Users {
			if user, ok := userMap[u.ID]; ok {
				v.Users[i] = user.ConvertSimple()
			}
		}
	}

	return resp, nil
}
