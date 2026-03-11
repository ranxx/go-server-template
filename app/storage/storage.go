package storage

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/storage"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// Storage storage
type Storage struct {
}

// NewStorage new storage
func NewStorage() *Storage {
	return &Storage{}
}

var allowedTypes = map[string]bool{
	"avatar": true,
}

func getFileHost(Type string) string {
	return config.GetConfig().S3.Endpoint
}

// Upload upload file
func (s *Storage) Upload(ctx context.Context, uid string, req *gin.Context) (*types.StorageUploadResponse, error) {
	file, err := req.FormFile("file")
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	reader, err := file.Open()
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	defer reader.Close()

	Type, ok := req.GetPostForm("type")
	if !ok {
		log.Logrus().Errorln("type is required")
		return nil, errors.NewErrCode(errors.ErrBadRequest, "type is required")
	}
	if !allowedTypes[Type] {
		log.Logrus().Errorln("type not allowed")
		return nil, errors.NewErrCode(errors.ErrBadRequest, "type not allowed")
	}

	key := "/" + strings.ToLower(Type) + "/" + utils.Hash(uid, file.Filename) + filepath.Ext(file.Filename)
	if Type == strings.ToLower("avatar") {
		key = "/Template/Avatar/UserUpload/" + utils.Hash(uid, file.Filename) + filepath.Ext(file.Filename)
	}

	if err := storage.Get().Save(ctx, key, file.Filename, file.Size, reader); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.StorageUploadResponse{URL: getFileHost(Type) + key}, nil
}
