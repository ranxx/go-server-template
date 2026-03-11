package dao

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
)

// ISetting interface
type ISetting interface {
	Get(ctx context.Context) (*models.Setting, error)

	Update(ctx context.Context, setting *models.Setting) error

	UpdateEmail(ctx context.Context, email models.SettingEmail) error

	UpdateState(ctx context.Context, state models.SettingState) error

	UpdateNewUserDays(ctx context.Context, newUserDays int) error
}

type settingDao struct {
	filePath string
	mu       sync.RWMutex
}

var (
	_settingDao  ISetting
	_settingOnce sync.Once
)

// GetSetting creates a new setting dao
func GetSetting() ISetting {
	_settingOnce.Do(func() {
		// 默认保存在 storage 目录下
		path := "data/settings.json"
		dir := filepath.Dir(path)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			_ = os.MkdirAll(dir, 0755)
		}
		_settingDao = &settingDao{
			filePath: path,
		}
	})
	return _settingDao
}

func (d *settingDao) Get(ctx context.Context) (*models.Setting, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if _, err := os.Stat(d.filePath); os.IsNotExist(err) {
		return &models.Setting{}, nil
	}

	data, err := os.ReadFile(d.filePath)
	if err != nil {
		return nil, err
	}

	var setting models.Setting
	if err := json.Unmarshal(data, &setting); err != nil {
		return nil, err
	}

	return &setting, nil
}

func (d *settingDao) Update(ctx context.Context, setting *models.Setting) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	data, err := json.MarshalIndent(setting, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(d.filePath, data, 0644)
}

func (d *settingDao) UpdateEmail(ctx context.Context, email models.SettingEmail) error {
	setting, err := d.Get(ctx)
	if err != nil {
		return err
	}
	setting.Email = email
	return d.Update(ctx, setting)
}

func (d *settingDao) UpdateState(ctx context.Context, state models.SettingState) error {
	setting, err := d.Get(ctx)
	if err != nil {
		return err
	}
	setting.State = state
	return d.Update(ctx, setting)
}

func (d *settingDao) UpdateNewUserDays(ctx context.Context, newUserDays int) error {
	setting, err := d.Get(ctx)
	if err != nil {
		return err
	}
	setting.NewUserDays = newUserDays
	return d.Update(ctx, setting)
}
