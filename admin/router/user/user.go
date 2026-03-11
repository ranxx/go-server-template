package user

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/user"
	"github.com/ranxx/go-server-template/internal/errors"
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

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录
// @Tags users
// @Accept json
// @Produce json
// @Param body body types.AdminUserLoginRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminUserLoginResponse} "成功返回"
// @Router /users/login [post]
func (u *User) Login(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminUserLoginRequest)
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

// List 用户列表
// @Summary 用户列表
// @Description 用户列表
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminUserListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminUserListResponse} "成功返回"
// @Router /users [get]
func (u *User) List(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminUserListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().List(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Update 更新用户
// @Summary 更新用户
// @Description 更新用户
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminUserUpdateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminUserUpdateResponse} "成功返回"
// @Router /users [put]
func (u *User) Update(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminUserUpdateRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().Update(ctx, req)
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
// @Param body body types.AdminUserDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminUserDeleteResponse} "成功返回"
// @Router /users [delete]
func (u *User) Delete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminUserDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := user.NewUser().Delete(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
