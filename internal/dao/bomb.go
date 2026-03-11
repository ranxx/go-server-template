package dao

import (
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IBomb 炸弹接口
type IBomb interface {
	// Get 根据ID获取炸弹
	Get(ctx context.Context, id string) (*models.Bomb, error)

	// GetByHashID 根据HashID获取炸弹
	GetByHashID(ctx context.Context, hashID string) (*models.Bomb, error)

	// Create 创建炸弹
	Create(ctx context.Context, items ...*models.Bomb) error

	// Update 更新炸弹
	Update(ctx context.Context, id string, updates map[string]any) error

	// List 获取炸弹列表
	List(ctx context.Context, filter map[string]interface{}, page, size int64) ([]*models.Bomb, int64, error)

	// Delete 删除炸弹
	Delete(ctx context.Context, ids ...string) error
}

var (
	_bomb IBomb = &bomb{}
)

type bomb struct{}

// GetBomb 获取炸弹DAO实例
func GetBomb() IBomb {
	if _bomb != nil {
		return _bomb
	}
	_bomb = &bomb{}
	return _bomb
}

func (b *bomb) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (b *bomb) Get(ctx context.Context, id string) (*models.Bomb, error) {
	db := b.getDB(ctx)

	var bomb models.Bomb
	err := db.WithContext(ctx).Model(&models.Bomb{}).Where("id = ?", id).First(&bomb).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrBombNotFound)
	}

	return &bomb, nil
}

func (b *bomb) GetByHashID(ctx context.Context, hashID string) (*models.Bomb, error) {
	db := b.getDB(ctx)

	var bomb models.Bomb
	err := db.WithContext(ctx).Model(&models.Bomb{}).Where("hash_id = ?", hashID).First(&bomb).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrBombNotFound)
	}

	return &bomb, nil
}

func (b *bomb) Create(ctx context.Context, items ...*models.Bomb) error {
	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.Bomb{}).Create(items).Error
}

func (b *bomb) Update(ctx context.Context, id string, updates map[string]any) error {
	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.Bomb{}).Where("id = ?", id).Updates(updates).Error
}

func (b *bomb) List(ctx context.Context, filter map[string]interface{}, page, size int64) ([]*models.Bomb, int64, error) {
	query := b.getDB(ctx).WithContext(ctx).Model(&models.Bomb{})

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
	// 	err = b.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'bombs'").Scan(&count).Error
	// } else {
	// }
	err = query.Count(&count).Error

	if err != nil {
		return nil, 0, err
	}

	if count <= 0 {
		return []*models.Bomb{}, 0, nil
	}

	var list []*models.Bomb
	if err := db.Pager(query.Order("created_at DESC"), page, size).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, count, nil
}

func (b *bomb) Delete(ctx context.Context, ids ...string) error {
	if len(ids) == 0 {
		return nil
	}

	db := b.getDB(ctx)
	return db.WithContext(ctx).Model(&models.Bomb{}).Where("id in ?", ids).Delete(nil).Error
}
