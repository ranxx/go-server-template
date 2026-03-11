package setting

import (
	"context"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/types"
)

// Setting setting
type Setting struct {
}

// NewSetting new setting
func NewSetting() *Setting {
	return &Setting{}
}

// Get 获取设置
func (s *Setting) Get(ctx context.Context, req *types.SettingRequest) (*types.SettingResponse, error) {
	item, err := dao.GetSetting().Get(ctx)
	if err != nil {
		return nil, err
	}

	return &types.SettingResponse{
		Setting: &types.Setting{
			NewUserDays: item.NewUserDays,
		},
	}, nil
}

// UpdateNewUserDays 更新新用户天数设置
func (s *Setting) UpdateNewUserDays(ctx context.Context, req *types.SettingNewUserDaysRequest) (*types.SettingNewUserDaysResponse, error) {
	err := dao.GetSetting().UpdateNewUserDays(ctx, req.NewUserDays)
	if err != nil {
		return nil, err
	}

	return &types.SettingNewUserDaysResponse{}, nil
}
