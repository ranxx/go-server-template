package storage

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/storage"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Storage storage
type Storage struct {
}

// NewStorage new storage
func NewStorage() *Storage {
	return &Storage{}
}

// Upload 文件上传
// @Summary 文件上传
// @Description 文件上传
// @Tags storage
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param file formData file true "上传文件"
// @Param type formData string true "文件类型 avatar/等"
// @Success 200 {object} errors.Response{data=types.StorageUploadResponse} "成功返回"
// @Router /storage/upload [post]
func (s *Storage) Upload(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	fmt.Println(ctx.Request.Header.Get("Content-Type"))

	resp, err := storage.NewStorage().Upload(ctx, uid, ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
