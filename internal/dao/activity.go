package dao

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IActivity interface
type IActivity interface {
	// 基本 CRUD 操作
	Get(ctx context.Context, id int64) (*models.Activity, error)

	Create(ctx context.Context, item *models.Activity) error

	Update(ctx context.Context, id int64, updates map[string]any) error

	Delete(ctx context.Context, ids ...int64) error

	// 高级查询
	List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.Activity, error)

	GetByUserIDAndTypeAndRID(ctx context.Context, userID string, activityType constants.ActivityType, rid string) (*models.Activity, error)
}

var (
	_activity IActivity = &activity{}
)

type activity struct {
}

// GetActivity get activity dao
func GetActivity() IActivity {
	if _activity != nil {
		return _activity
	}
	_activity = &activity{}
	return _activity
}

func (a *activity) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (a *activity) Get(ctx context.Context, id int64) (*models.Activity, error) {
	db := a.getDB(ctx)

	var item models.Activity

	err := db.WithContext(ctx).Model(&models.Activity{}).Where("id = ?", id).First(&item).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrNotFound)
	}

	return &item, nil
}

func (a *activity) Create(ctx context.Context, item *models.Activity) error {
	db := a.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Activity{}).Create(item).Error
}

func (a *activity) Update(ctx context.Context, id int64, updates map[string]any) error {
	db := a.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Activity{}).Where("id = ?", id).Updates(updates).Error
}

func (a *activity) Delete(ctx context.Context, ids ...int64) error {
	if len(ids) <= 0 {
		return nil
	}
	db := a.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Activity{}).Where("id in ?", ids).Delete(&models.Activity{}).Error
}

func (a *activity) List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.Activity, error) {
	dbase := a.getDB(ctx)
	var count int64
	var items []*models.Activity

	query := dbase.WithContext(ctx).Model(&models.Activity{})

	for k, v := range filter {
		switch vs := v.(type) {
		case []interface{}:
			query = query.Where(k, vs...)
		default:
			query = query.Where(k, v)
		}
	}

	var err error
	// if len(filter) == 0 {
	// 	err = a.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'activities'").Scan(&count).Error
	// } else {
	// }
	err = query.Count(&count).Error

	if count == 0 {
		return 0, []*models.Activity{}, nil
	}

	// 获取分页数据
	err = db.Pager(query.Order("created_at DESC"), page, size).Find(&items).Error
	if err != nil {
		return 0, nil, err
	}

	return count, items, nil
}

func (a *activity) GetByUserIDAndTypeAndRID(ctx context.Context, userID string, activityType constants.ActivityType, rid string) (*models.Activity, error) {
	db := a.getDB(ctx)

	var item models.Activity

	err := db.WithContext(ctx).Model(&models.Activity{}).
		Where("user_id = ? AND type = ? AND rid = ?", userID, activityType, rid).
		First(&item).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrNotFound)
	}

	return &item, nil
}
