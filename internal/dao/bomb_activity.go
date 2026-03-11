package dao

import (
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IBombActivity 炸弹活动接口
type IBombActivity interface {
	// Get 根据ID获取炸弹活动
	Get(ctx context.Context, id int64) (*models.BombActivity, error)

	// Create 创建炸弹活动
	Create(ctx context.Context, activity *models.BombActivity) error

	// Update 更新炸弹活动
	Update(ctx context.Context, activity *models.BombActivity) error

	// List 获取炸弹活动列表
	List(ctx context.Context, filter map[string]interface{}, page, size int64, order string) ([]*models.BombActivity, int64, error)

	// Delete 删除炸弹活动
	Delete(ctx context.Context, ids ...int64) error

	// GetEnabledActivities 获取所有启用的活动
	GetEnabledActivities(ctx context.Context) ([]*models.BombActivity, error)
}

var (
	_bombActivity IBombActivity = &bombActivity{}
)

type bombActivity struct{}

// GetBombActivity 获取炸弹活动DAO实例
func GetBombActivity() IBombActivity {
	if _bombActivity != nil {
		return _bombActivity
	}
	_bombActivity = &bombActivity{}
	return _bombActivity
}

func (b *bombActivity) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (b *bombActivity) Get(ctx context.Context, id int64) (*models.BombActivity, error) {
	db := b.getDB(ctx)

	var activity models.BombActivity
	err := db.WithContext(ctx).Model(&models.BombActivity{}).Where("id = ?", id).First(&activity).Error
	if err != nil {
		return nil, err
	}

	return &activity, nil
}

func (b *bombActivity) Create(ctx context.Context, activity *models.BombActivity) error {
	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.BombActivity{}).Create(activity).Error
}

func (b *bombActivity) Update(ctx context.Context, activity *models.BombActivity) error {
	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.BombActivity{}).Where("id = ?", activity.ID).Save(activity).Error
}

func (b *bombActivity) List(ctx context.Context, filter map[string]interface{}, page, size int64, order string) ([]*models.BombActivity, int64, error) {
	query := b.getDB(ctx).WithContext(ctx).Model(&models.BombActivity{})

	for k, v := range filter {
		query = query.Where(k, v)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	list := []*models.BombActivity{}
	if err := db.Pager(query, page, size).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, count, nil
}

func (b *bombActivity) Delete(ctx context.Context, ids ...int64) error {
	db := b.getDB(ctx)
	return db.WithContext(ctx).Delete(&models.BombActivity{}, "id IN ?", ids).Error
}

func (b *bombActivity) GetEnabledActivities(ctx context.Context) ([]*models.BombActivity, error) {
	db := b.getDB(ctx)
	var list []*models.BombActivity
	err := db.WithContext(ctx).Model(&models.BombActivity{}).Where("enabled = ?", true).Find(&list).Error
	return list, err
}
