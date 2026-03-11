package user

import (
	"context"
	"strings"

	"github.com/ranxx/go-server-template/internal/auth"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// User user
type User struct {
}

// NewUser new user
func NewUser() *User {
	return &User{}
}

// ConvertToTypesUser convert to types.User
func ConvertToTypesUser(u *models.User) *types.User {
	if u == nil {
		return nil
	}
	inviteCount, _ := dao.GetInvite().CountByUserID(context.Background(), u.GetID())
	resp := types.User{
		ID:          u.GetID(),
		Name:        u.Name,
		Avatar:      u.Avatar,
		NickName:    u.NickName,
		Email:       u.Email,
		CreatedAt:   u.CreatedAt.Unix(),
		InviteCode:  u.InviteCode,
		InviteTotal: inviteCount,
		Robot:       &u.Robot,
		Type:        u.Type,
		NewUser:     u.NewUser,
		Extra:       u.Extra,
	}
	return &resp
}

// Login 管理员登录
func (u *User) Login(ctx context.Context, req *types.AdminUserLoginRequest) (*types.AdminUserLoginResponse, error) {
	item, err := dao.GetUser().GetByName(ctx, req.Username)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if !item.IsAdmin() {
		err := errors.NewErrCode(errors.ErrPermissionDenied, "No admin permission")
		log.Logrus().Warnln(err)
		return nil, err
	}

	if utils.Hash(req.Password) != item.Pwd {
		err := errors.NewErrCode(errors.ErrPermissionDenied, "Invalid credentials")
		log.Logrus().Warnln(err)
		return nil, err
	}

	token, err := auth.GenerateJWT(item)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.AdminUserLoginResponse{
		Token: token,
		User:  ConvertToTypesUser(item),
	}, nil
}

// List 获取用户列表（管理员）
func (u *User) List(ctx context.Context, req *types.AdminUserListRequest) (*types.AdminUserListResponse, error) {
	filter := make(map[string]interface{})
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		filter["name like ? or lower_name like ? or nick_name like ? or email like ?"] =
			[]interface{}{keyword, keyword, keyword, keyword}
	}
	if req.Type != nil {
		if !req.Type.IsValid() {
			filter["(type & ?) = ?"] = []interface{}{*req.Type, *req.Type}
		} else {
			filter["(type & ?) != 0"] = *req.Type
		}
	}
	if req.PrivyID != nil && len(*req.PrivyID) > 0 {
		filter["privy_id = ?"] = *req.PrivyID
	}
	if req.OliveMemberID != nil && len(*req.OliveMemberID) > 0 {
		filter["olive_member_id = ?"] = *req.OliveMemberID
	}
	if req.Name != nil && len(*req.Name) > 0 {
		filter["name = ?"] = *req.Name
	}
	if len(req.UserIds) > 0 {
		filter["uuid in ?"] = req.UserIds
	}

	items, total, err := dao.GetUser().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.User, 0, len(items))
	for _, item := range items {
		list = append(list, ConvertToTypesUser(item))
	}

	return &types.AdminUserListResponse{
		Total: total,
		Items: list,
	}, nil
}

// Update 更新用户信息
func (u *User) Update(ctx context.Context, req *types.AdminUserUpdateRequest) (*types.AdminUserUpdateResponse, error) {
	item, err := dao.GetUser().Get(ctx, req.ID)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	updates := make(map[string]any)
	if req.Name != nil {
		updates["name"] = *req.Name
		updates["lower_name"] = strings.ToLower(*req.Name)
	}
	if req.NickName != nil {
		updates["nick_name"] = *req.NickName
	}
	if req.Avatar != nil {
		updates["avatar"] = *req.Avatar
	}
	if req.PrivyID != nil {
		updates["privy_id"] = *req.PrivyID
	}
	if req.Pwd != nil {
		updates["pwd"] = utils.Hash(*req.Pwd)
	}
	if req.OliveMemberID != nil {
		updates["olive_member_id"] = *req.OliveMemberID
	}
	if req.AppleDeviceToken != nil {
		updates["apple_device_token"] = *req.AppleDeviceToken
	}
	if req.AppleActivityToken != nil {
		updates["apple_activity_token"] = *req.AppleActivityToken
	}
	if req.AppleBundleID != nil {
		updates["apple_bundle_id"] = *req.AppleBundleID
	}
	if req.InviteCode != nil {
		updates["invite_code"] = *req.InviteCode
	}
	if req.CACode != nil {
		updates["ca_code"] = *req.CACode
	}
	if req.StoreCredit != nil {
		updates["store_credit"] = req.StoreCredit
	}
	if req.PromoBalance != nil {
		updates["promo_balance"] = req.PromoBalance
	}
	if req.FrozenPromoBalance != nil {
		updates["frozen_promo_balance"] = req.FrozenPromoBalance
	}
	if req.BidTicket != nil {
		updates["bid_ticket"] = *req.BidTicket
	}
	if req.Robot != nil {
		updates["robot"] = *req.Robot
	}
	if req.Items != nil {
		updates["items"] = *req.Items
	}
	if req.Type != nil {
		updates["type"] = *req.Type
	}

	if len(updates) > 0 {
		if err := dao.GetUser().Update(ctx, item.UUID, item.Version, updates); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
	}

	return &types.AdminUserUpdateResponse{}, nil
}

// Delete 删除用户
func (u *User) Delete(ctx context.Context, req *types.AdminUserDeleteRequest) (*types.AdminUserDeleteResponse, error) {
	// if err := dao.GetUser().Delete(ctx, req.Ids...); err != nil {
	// 	log.Logrus().Errorln(err)
	// 	return nil, err
	// }

	if !middleware.GetUserItemFromCtx1(ctx).IsSuper() {
		err := errors.NewErrCode(errors.ErrPermissionDenied, "No super admin permission")
		log.Logrus().Warnln(err)
		return nil, err
	}

	for _, uid := range req.Ids {
		if err := dao.GetUser().Delete(ctx, uid); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
	}
	return &types.AdminUserDeleteResponse{}, nil
}
