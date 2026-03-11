package user

import (
	"context"
	"strings"
	"time"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/dlock"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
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
	}
	return &resp
}

// ConvertToTypesUserNotSelf convert to types.User
func ConvertToTypesUserNotSelf(u *models.User) *types.User {
	if u == nil {
		return nil
	}
	resp := types.User{
		ID:       u.GetID(),
		Name:     u.Name,
		Avatar:   u.Avatar,
		NickName: u.NickName,
	}
	return &resp
}

// Login 用户登录
func (u *User) Login(ctx context.Context, req *types.UserLoginRequest) (*types.UserLoginResponse, error) {
	return nil, nil
}

// GetProfile get profile
func (u *User) GetProfile(ctx context.Context, uid string, req *types.UserGetProfileRequest) (*types.UserGetProfileResponse, error) {
	if len(req.Name) > 0 {
		user, err := dao.GetUser().GetByName(ctx, req.Name)
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
		return &types.UserGetProfileResponse{
			User: ConvertToTypesUserNotSelf(user),
		}, nil
	}

	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.UserGetProfileResponse{
		User: ConvertToTypesUser(user),
	}, nil
}

// Name set name
func (u *User) Name(ctx context.Context, uid string, req *types.UserNameRequest) (*types.UserNameResponse, error) {
	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	existingUser, err := dao.GetUser().GetByName(ctx, req.Name)
	if err != nil && !errors.IsCode(err, errors.ErrUserNotFound) {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if existingUser != nil && existingUser.ID != user.ID {
		recommend := NameUnique(true, req.Name, user.Email)
		log.Logrus().Printf("Username %s already exists, recommend %s", req.Name, recommend)
		return &types.UserNameResponse{
			Exist:     true,
			Recommend: recommend,
		}, nil
	}

	user.Name = req.Name
	err = dao.GetUser().Update(ctx, user.GetID(), user.Version, map[string]any{"name": user.Name, "lower_name": strings.ToLower(user.Name)})
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.UserNameResponse{}, nil
}

// Exist name exist
func (u *User) Exist(ctx context.Context, uid string, req *types.UserNameExistRequest) (*types.UserNameExistResponse, error) {
	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	existingUser, err := dao.GetUser().GetByName(ctx, req.Name)
	if err != nil && !errors.IsCode(err, errors.ErrUserNotFound) {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if existingUser != nil && existingUser.ID != user.ID {
		return &types.UserNameExistResponse{
			Exist: true,
		}, nil
	}

	return &types.UserNameExistResponse{
		Exist: false,
	}, nil
}

// NickName set nick name
func (u *User) NickName(ctx context.Context, uid string, req *types.UserNickNameRequest) (*types.UserNickNameResponse, error) {
	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	user.NickName = req.NickName
	err = dao.GetUser().UpdateNickName(ctx, user.GetID(), user.Version, user.NickName)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.UserNickNameResponse{}, nil
}

// Avatar set avatar
func (u *User) Avatar(ctx context.Context, uid string, req *types.UserAvatarRequest) (*types.UserAvatarResponse, error) {
	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	user.Avatar = req.Avatar
	err = dao.GetUser().UpdateAvatar(ctx, user.GetID(), user.Version, user.Avatar)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	// openim.GetClient().Update(ctx, user.UUID, user.Name, user.Avatar)

	return &types.UserAvatarResponse{}, nil
}

// Invite set avatar
func (u *User) Invite(ctx context.Context, uid string, req *types.UserInviteRequest) (*types.UserInviteResponse, error) {
	cancel, ok, err := dlock.GetLockerInstance().GetLocker(ctx, constants.RedisKeyUserInviteLock+uid, uid, time.Second*5)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if !ok {
		log.Logrus().Errorln("frequent requests")
		return nil, errors.NewCode(errors.ErrFrequentRequests)
	}
	defer cancel()

	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	byUser, err := dao.GetUser().GetByInviteCode(ctx, req.InviteCode)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	exists, err := dao.GetInvite().GetByInvitedUserID(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if exists != nil {
		return nil, errors.NewCode(errors.ErrAlreadyInvited)
	}

	if err := dao.GetInvite().Create(ctx, &models.Invite{
		UserID:        byUser.GetID(),
		InviteCode:    user.InviteCode,
		InvitedUserID: user.GetID(),
	}); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.UserInviteResponse{}, nil
}

// Search search users
func (u *User) Search(ctx context.Context, uid string, req *types.UserSearchRequest) (*types.UserSearchResponse, error) {
	users, err := dao.GetUser().SearchByKeyword(ctx, req.Keyword)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	userSimples := make([]*models.UserSimple, 0, len(users))
	for _, user := range users {
		userSimples = append(userSimples, &models.UserSimple{
			ID:     user.GetID(),
			Name:   user.Name,
			Avatar: user.Avatar,
		})
	}

	return &types.UserSearchResponse{
		Users: userSimples,
	}, nil
}

// Delete delete user
func (u *User) Delete(ctx context.Context, uid string, req *types.UserDeleteRequest) (*types.UserDeleteResponse, error) {
	user, err := dao.GetUser().Get(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	_ = user

	if err := dao.GetUser().Delete(ctx, uid); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.UserDeleteResponse{}, nil
}
