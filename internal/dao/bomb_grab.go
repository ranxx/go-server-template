package dao

import (
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IBombGrab 抢炸弹接口
type IBombGrab interface {
	// Get 根据ID获取抢炸弹记录
	Get(ctx context.Context, id string) (*models.BombGrab, error)

	// Create 创建抢炸弹记录
	Create(ctx context.Context, grab *models.BombGrab) error

	// GetByBombIDAndUserID 根据炸弹ID和用户ID获取抢炸弹记录
	GetByBombIDAndUserID(ctx context.Context, bombID string, userID string) (*models.BombGrab, error)

	// List 获取抢炸弹记录列表
	List(ctx context.Context, filter map[string]any, page, size int64) ([]*models.BombGrab, int64, error)

	// StatisticsTotal 统计每个炸弹被抢次数
	StatisticsTotal(ctx context.Context, bombIds ...string) (map[string]int64, error)

	// UpdateWin 更新中奖状态
	UpdateWin(ctx context.Context, id string, win bool) error

	// GetByBombID 根据炸弹ID获取抢炸弹记录列表
	Delete(ctx context.Context, ids ...string) error
}

var (
	_bombGrab IBombGrab = &bombGrab{}
)

type bombGrab struct{}

// GetBombGrab 获取抢炸弹DAO实例
func GetBombGrab() IBombGrab {
	if _bombGrab != nil {
		return _bombGrab
	}
	_bombGrab = &bombGrab{}
	return _bombGrab
}

func (b *bombGrab) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (b *bombGrab) Get(ctx context.Context, id string) (*models.BombGrab, error) {
	db := b.getDB(ctx)

	var grab models.BombGrab
	err := db.WithContext(ctx).Model(&models.BombGrab{}).Where("id = ?", id).First(&grab).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrBombGrabNotFound)
	}

	return &grab, nil
}

func (b *bombGrab) Create(ctx context.Context, grab *models.BombGrab) error {
	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.BombGrab{}).Create(grab).Error
}

func (b *bombGrab) GetByBombIDAndUserID(ctx context.Context, bombID string, userID string) (*models.BombGrab, error) {
	db := b.getDB(ctx)

	var grab models.BombGrab
	err := db.WithContext(ctx).Model(&models.BombGrab{}).Where("bomb_id = ? AND user_id = ?", bombID, userID).First(&grab).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrBombGrabNotFound)
	}

	return &grab, nil
}

func (b *bombGrab) GetByBombID(ctx context.Context, bombID string) ([]*models.BombGrab, error) {
	db := b.getDB(ctx)

	var list []*models.BombGrab
	err := db.WithContext(ctx).Model(&models.BombGrab{}).Where("bomb_id = ?", bombID).Find(&list).Error
	if err != nil {
		return nil, err
	}

	return list, nil
}

func (b *bombGrab) List(ctx context.Context, filter map[string]any, page, size int64) ([]*models.BombGrab, int64, error) {
	query := b.getDB(ctx).WithContext(ctx).Model(&models.BombGrab{})

	// 应用过滤条件
	for k, v := range filter {
		switch vs := v.(type) {
		case []interface{}:
			query = query.Where(k, vs...)
		default:
			query = query.Where(k, v)
		}
	}

	var count int64
	var err error
	// if len(filter) == 0 {
	// 	err = b.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'bomb_grabs'").Scan(&count).Error
	// } else {
	// }
	err = query.Count(&count).Error

	if err != nil {
		return nil, 0, err
	}

	if count <= 0 {
		return []*models.BombGrab{}, 0, nil
	}

	var list []*models.BombGrab
	if err := db.Pager(query.Order("created_at DESC"), page, size).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, count, nil
}

func (b *bombGrab) StatisticsTotal(ctx context.Context, bombIds ...string) (map[string]int64, error) {
	if len(bombIds) == 0 {
		return make(map[string]int64), nil
	}

	db := b.getDB(ctx)

	type Result struct {
		BombID string `json:"bomb_id" gorm:"column:bomb_id"`
		Total  int64  `json:"total" gorm:"column:total"`
	}

	var results []Result
	err := db.WithContext(ctx).Model(&models.BombGrab{}).
		Select("bomb_id, COUNT(*) as total").
		Where("bomb_id IN ?", bombIds).
		Group("bomb_id").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	stats := make(map[string]int64)
	for _, r := range results {
		stats[r.BombID] = r.Total
	}

	return stats, nil
}

func (b *bombGrab) UpdateWin(ctx context.Context, id string, win bool) error {
	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.BombGrab{}).Where("id = ?", id).Update("win", win).Error
}

func (b *bombGrab) Delete(ctx context.Context, ids ...string) error {
	if len(ids) == 0 {
		return nil
	}

	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.BombGrab{}).Where("id in ?", ids).Delete(nil).Error
}
