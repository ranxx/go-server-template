package common

import (
	"time"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
)

// IsNewUser check if user is new user
func IsNewUser(ctx context.Context, user *models.User) (bool, error) {
	setting, err := dao.GetSetting().Get(ctx)
	if err != nil {
		return false, err
	}

	if setting.NewUserDays == 0 {
		return false, nil
	}

	if user.CreatedAt.AddDate(0, 0, setting.NewUserDays).After(time.Now()) {
		return true, nil
	}

	return false, nil
}
