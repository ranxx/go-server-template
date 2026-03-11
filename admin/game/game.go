package game

import (
	"context"
	"encoding/json"

	"github.com/ranxx/go-server-template/internal/cache"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/models"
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
func (g *Game) HistoryList(ctx context.Context, req *types.AdminGameHistoryListRequest) (*types.AdminGameHistoryListResponse, error) {
	filter := make(map[string]interface{})
	if req.Keyword != "" {
		filter["name like ?"] = "%" + req.Keyword + "%"
	}
	if req.Type != nil && *req.Type > 0 {
		filter["type = ?"] = *req.Type
	}
	if len(req.UserIds) > 0 {
		userIdsJSON, err := json.Marshal(req.UserIds)
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
		filter["JSON_OVERLAPS(user_ids, ?)"] = string(userIdsJSON)
	}

	total, items, err := dao.GetGameHistory().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	// Fetch users for Owner and Users list
	userIds := make([]string, 0)
	for _, item := range items {
		if item.Owner != "" {
			userIds = append(userIds, item.Owner)
		}
		userIds = append(userIds, item.UserIds...)
	}

	userMap, err := cache.BatchGetUsersByIds(ctx, userIds...)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.GameHistoryItem, 0, len(items))
	for _, item := range items {
		tmp := &types.GameHistoryItem{
			ID:        item.ID,
			Name:      item.Name,
			Type:      item.Type,
			Users:     make([]*models.UserSimple, 0, len(item.UserIds)),
			Status:    item.Status,
			CreatedAt: item.CreatedAt.Unix(),
			Finish:    item.Finish,
			Extra:     item.Extra,
			Settle:    item.Settle,
		}
		for _, uid := range item.UserIds {
			if u, ok := userMap[uid]; ok {
				tmp.Users = append(tmp.Users, u.ConvertSimple())
			}
		}
		if len(item.Owner) > 0 {
			tmp.Owner = userMap[item.Owner].ConvertSimple()
		}
		list = append(list, tmp)
	}

	return &types.AdminGameHistoryListResponse{
		Total: total,
		Items: list,
	}, nil
}

// HistoryDelete 删除游戏历史
func (g *Game) HistoryDelete(ctx context.Context, req *types.AdminGameHistoryDeleteRequest) (*types.AdminGameHistoryDeleteResponse, error) {
	if err := dao.GetGameHistory().Delete(ctx, req.Ids...); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return &types.AdminGameHistoryDeleteResponse{}, nil
}
