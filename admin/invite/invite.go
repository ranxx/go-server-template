package invite

import (
	"context"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Invite invite
type Invite struct {
}

// NewInvite new invite
func NewInvite() *Invite {
	return &Invite{}
}

// List list invites
func (i *Invite) List(ctx context.Context, req *types.AdminInviteListRequest) (*types.AdminInviteListResponse, error) {
	filter := make(map[string]interface{})
	if req.Keyword != "" {
		filter["invite_code like ?"] = "%" + req.Keyword + "%"
	}
	if req.InviteCode != nil && len(*req.InviteCode) > 0 {
		filter["invite_code"] = *req.InviteCode
	}
	if req.InvitedUserID != nil && len(*req.InvitedUserID) > 0 {
		filter["invited_user_id"] = *req.InvitedUserID
	}
	if len(req.UserIds) > 0 {
		filter["user_id in ?"] = req.UserIds
	}

	total, items, err := dao.GetInvite().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.Invite, 0, len(items))
	for _, item := range items {
		list = append(list, &types.Invite{
			ID:            item.ID,
			UserID:        item.UserID,
			InvitedUserID: item.InvitedUserID,
			InviteCode:    item.InviteCode,
			CreatedAt:     item.CreatedAt.Unix(),
		})
	}

	return &types.AdminInviteListResponse{
		Total: total,
		Items: list,
	}, nil
}

// Update update invite
func (i *Invite) Update(ctx context.Context, req *types.AdminInviteUpdateRequest) (*types.AdminInviteUpdateResponse, error) {
	item, err := dao.GetInvite().Get(ctx, req.ID)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	updates := make(map[string]any)
	if req.InvitedUserID != nil && len(*req.InvitedUserID) > 0 {
		updates["invited_user_id"] = *req.InvitedUserID
	}
	if req.InviteCode != nil && len(*req.InviteCode) > 0 {
		updates["invite_code"] = *req.InviteCode
	}

	if len(updates) > 0 {
		if err := dao.GetInvite().Update(ctx, req.ID, item.Version, updates); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
	}

	return &types.AdminInviteUpdateResponse{}, nil
}

// Delete delete invites
func (i *Invite) Delete(ctx context.Context, req *types.AdminInviteDeleteRequest) (*types.AdminInviteDeleteResponse, error) {
	if err := dao.GetInvite().Delete(ctx, req.Ids...); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return &types.AdminInviteDeleteResponse{}, nil
}
