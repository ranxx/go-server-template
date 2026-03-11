package dao

import (
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IVersion interface
type IVersion interface {
	// 基本 CRUD 操作
	Get(ctx context.Context, id int64) (*models.Version, error)

	Create(ctx context.Context, item *models.Version) error

	Update(ctx context.Context, id int64, updates map[string]any) error

	Delete(ctx context.Context, ids ...int64) error

	// 业务相关操作
	GetLatest(ctx context.Context, internal bool) (*models.Version, error)

	GetByBuild(ctx context.Context, build int64) (*models.Version, error)

	GetByVersionAndBuild(ctx context.Context, version string, build int64) (*models.Version, error)

	// 列表查询
	List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.Version, error)
}

var (
	_version IVersion = &version{}
)

type version struct {
}

// GetVersion get version dao
func GetVersion() IVersion {
	if _version != nil {
		return _version
	}
	_version = &version{}
	return _version
}

func (v *version) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (v *version) Get(ctx context.Context, id int64) (*models.Version, error) {
	db := v.getDB(ctx)

	var item models.Version

	err := db.WithContext(ctx).Model(&models.Version{}).Where("id = ?", id).First(&item).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrVersionNotFound)
	}

	return &item, nil
}

func (v *version) Create(ctx context.Context, item *models.Version) error {
	db := v.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Version{}).Create(item).Error
}

func (v *version) Update(ctx context.Context, id int64, updates map[string]any) error {
	db := v.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Version{}).Where("id = ?", id).Updates(updates).Error
}

func (v *version) Delete(ctx context.Context, ids ...int64) error {
	if len(ids) <= 0 {
		return nil
	}
	db := v.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Version{}).Where("id in ?", ids).Delete(&models.Version{}).Error
}

func (v *version) GetLatest(ctx context.Context, internal bool) (*models.Version, error) {
	db := v.getDB(ctx)

	var item models.Version

	query := db.WithContext(ctx).Model(&models.Version{}).
		Where("publish = ?", true).
		Where("invalid = ?", false)

	if !internal {
		query = query.Where("internal = ?", false)
	}

	err := query.Order("build DESC, id DESC").First(&item).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrVersionNotFound)
	}

	return &item, nil
}

func (v *version) GetByBuild(ctx context.Context, build int64) (*models.Version, error) {
	db := v.getDB(ctx)

	var item models.Version

	err := db.WithContext(ctx).Model(&models.Version{}).Where("build = ?", build).First(&item).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrVersionNotFound)
	}

	return &item, nil
}

func (v *version) GetByVersionAndBuild(ctx context.Context, version string, build int64) (*models.Version, error) {
	db := v.getDB(ctx)

	var item models.Version

	err := db.WithContext(ctx).Model(&models.Version{}).Where("version = ? AND build = ?", version, build).First(&item).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrVersionNotFound)
	}

	return &item, nil
}

func (v *version) List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.Version, error) {
	query := v.getDB(ctx)

	var items []*models.Version
	var count int64

	query = query.WithContext(ctx).Model(&models.Version{})

	// 构建查询条件
	for k, v := range filter {
		switch vs := v.(type) {
		case []interface{}:
			query = query.Where(k, vs...)
		default:
			query = query.Where(k, v)
		}
	}

	// 获取总数
	err := query.Count(&count).Error
	if err != nil {
		return 0, nil, err
	}

	if count == 0 {
		return 0, []*models.Version{}, nil
	}

	// 获取分页数据
	err = db.Pager(query.Order("build DESC, id DESC"), page, size).Find(&items).Error
	if err != nil {
		return 0, nil, err
	}

	return count, items, nil
}
