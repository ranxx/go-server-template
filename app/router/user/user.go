package user

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/user"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/internal/username"
	"github.com/ranxx/go-server-template/pkg/log"
)

// User user
type User struct {
}

// NewUser new user
func NewUser() *User {
	return &User{}
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录
// @Tags users
// @Accept json
// @Produce json
// @Param body body types.UserLoginRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserLoginResponse} "成功返回"
// @Router /users/login [post]
func (u *User) Login(ctx *gin.Context) (interface{}, error) {
	req := new(types.UserLoginRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().Login(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Profile 获取用户信息
// @Summary 获取用户信息
// @Description 获取用户信息
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.UserGetProfileRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserGetProfileResponse} "成功返回"
// @Router /users/profile [get]
func (u *User) Profile(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserGetProfileRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().GetProfile(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Name 修改handle id
// @Summary 修改handle id
// @Description 修改handle id
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.UserNameRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserNameResponse} "成功返回"
// @Router /users/name [post]
func (u *User) Name(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserNameRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	_, errs := username.Get().Validate(req.Name)
	if len(errs) > 0 {
		log.Logrus().Errorln(errs)
		return nil, errors.NewErrCode(errors.ErrBadRequest, "invalid username")
	}

	resp, err := user.NewUser().Name(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Exist handle id是否存在
// @Summary handle id是否存在
// @Description handle id是否存在
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.UserNameExistRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserNameExistResponse} "成功返回"
// @Router /users/name/exist [post]
func (u *User) Exist(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserNameExistRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().Exist(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// NickName 修改用户昵称
// @Summary 修改用户昵称
// @Description 修改用户昵称
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.UserNickNameRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserNickNameResponse} "成功返回"
// @Router /users/nickname [post]
func (u *User) NickName(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserNickNameRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().NickName(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Avatar 修改用户头像
// @Summary 修改用户头像
// @Description 修改用户头像
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.UserAvatarRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserAvatarResponse} "成功返回"
// @Router /users/avatar [post]
func (u *User) Avatar(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserAvatarRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().Avatar(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Invite 绑定邀请关系
// @Summary 绑定邀请关系
// @Description 绑定邀请关系
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.UserInviteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserInviteResponse} "成功返回"
// @Router /users/invite [post]
func (u *User) Invite(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserInviteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().Invite(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Search 精确搜索用户
// @Summary 精确搜索用户
// @Description 精确搜索用户
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.UserSearchRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserSearchResponse} "成功返回"
// @Router /users/search [get]
func (u *User) Search(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserSearchRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().Search(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Delete 删除用户
// @Summary 删除用户
// @Description 删除用户
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.UserDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.UserDeleteResponse} "成功返回"
// @Router /users [delete]
func (u *User) Delete(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.UserDeleteRequest)

	resp, err := user.NewUser().Delete(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
