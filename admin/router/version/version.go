package version

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/version"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Version version
type Version struct {
}

// NewVersion new version
func NewVersion() *Version {
	return &Version{}
}

// Create 创建版本
// @Summary 创建版本
// @Description 创建版本
// @Tags version
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminVersionCreateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminVersionCreateResponse} "成功返回"
// @Router /versions [post]
func (v *Version) Create(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminVersionCreateRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := version.NewVersion().Create(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// List 版本列表
// @Summary 版本列表
// @Description 版本列表
// @Tags version
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminVersionListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminVersionListResponse} "成功返回"
// @Router /versions [get]
func (v *Version) List(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminVersionListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := version.NewVersion().List(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Update 更新版本
// @Summary 更新版本
// @Description 更新版本
// @Tags version
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminVersionUpdateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminVersionUpdateResponse} "成功返回"
// @Router /versions [put]
func (v *Version) Update(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminVersionUpdateRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := version.NewVersion().Update(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// Delete 删除版本
// @Summary 删除版本
// @Description 删除版本
// @Tags version
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminVersionDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminVersionDeleteResponse} "成功返回"
// @Router /versions [delete]
func (v *Version) Delete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminVersionDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := version.NewVersion().Delete(ctx, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
