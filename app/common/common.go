package common

import (
	"context"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/types"
)

// Common common
type Common struct{}

// NewCommon common
func NewCommon() *Common {
	return &Common{}
}

// Avatar 获取头像列表
func (c *Common) Avatar(ctx context.Context, req *types.CommonAvatarListRequest) (*types.CommonAvatarListResponse, error) {
	resp := &types.CommonAvatarListResponse{
		Items: make([]string, 0, len(avatarList)),
	}

	for _, v := range avatarList {
		resp.Items = append(resp.Items, config.GetConfig().S3.AvatarURL+v)
	}

	return resp, nil
}
