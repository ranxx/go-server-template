package dao

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// IItemsHistory interface
type IItemsHistory interface {
	// Get 根据ID获取道具历史记录
	Get(ctx context.Context, id int64) (*models.ItemsHistory, error)

	// Create 创建道具历史记录
	Create(ctx context.Context, item *models.ItemsHistory) error

	// Creates 批量创建道具历史记录
	Creates(ctx context.Context, items ...*models.ItemsHistory) error

	// List 获取道具历史记录列表
	List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.ItemsHistory, error)

	// ListByUserID 根据用户ID获取道具历史记录列表
	ListByUserID(ctx context.Context, userID string, page, size int64) (int64, []*models.ItemsHistory, error)

	// ListByUserIDAndReason 根据用户ID和变动原因获取道具历史记录列表
	ListByUserIDAndReason(ctx context.Context, userID string, reason constants.BalanceReason, page, size int64) (int64, []*models.ItemsHistory, error)

	// ListByUserIDAndRID 根据用户ID和资源ID获取道具历史记录列表
	ListByUserIDAndRID(ctx context.Context, userID string, rid string, page, size int64) (int64, []*models.ItemsHistory, error)

	// Delete 删除道具历史记录
	Delete(ctx context.Context, ids []int64) error

	// SumChangeByUserIDAndReason 统计用户变动金额
	SumChangeByUserIDAndReason(ctx context.Context, userID string, items []constants.Item, reasons ...constants.BalanceReason) (decimal.Decimal, error)
}

var (
	_itemsHistory IItemsHistory = &itemsHistory{}
)

type itemsHistory struct {
}

// GetItemsHistory 获取道具历史 dao
func GetItemsHistory() IItemsHistory {
	if _itemsHistory != nil {
		return _itemsHistory
	}
	_itemsHistory = &itemsHistory{}
	return _itemsHistory
}

func (i *itemsHistory) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (i *itemsHistory) Get(ctx context.Context, id int64) (*models.ItemsHistory, error) {
	db := i.getDB(ctx)

	var history models.ItemsHistory

	err := db.WithContext(ctx).Model(&models.ItemsHistory{}).Where("id = ?", id).First(&history).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrItemsHistoryNotFound)
	}

	return &history, nil
}

func (i *itemsHistory) Create(ctx context.Context, item *models.ItemsHistory) error {
	db := i.getDB(ctx)

	return db.WithContext(ctx).Create(item).Error
}

// Creates 批量创建道具历史记录
func (i *itemsHistory) Creates(ctx context.Context, items ...*models.ItemsHistory) error {
	if len(items) == 0 {
		return nil
	}
	db := i.getDB(ctx)

	return db.WithContext(ctx).CreateInBatches(items, len(items)).Error
}

func (i *itemsHistory) List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.ItemsHistory, error) {
	query := i.getDB(ctx).WithContext(ctx).Model(&models.ItemsHistory{})

	var total int64
	var histories []*models.ItemsHistory

	// 构建查询
	for k, v := range filter {
		switch vs := v.(type) {
		case []interface{}:
			query = query.Where(k, vs...)
		default:
			query = query.Where(k, v)
		}
	}

	var err error
	if len(filter) == 0 {
		err = i.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'items_histories'").Scan(&total).Error
	} else {
		err = query.Count(&total).Error
	}

	if total == 0 {
		return 0, []*models.ItemsHistory{}, nil
	}

	err = query.Order("id desc").Offset(int((page - 1) * size)).Limit(int(size)).Find(&histories).Error
	if err != nil {
		return 0, nil, err
	}

	return total, histories, nil
}

func (i *itemsHistory) ListByUserID(ctx context.Context, userID string, page, size int64) (int64, []*models.ItemsHistory, error) {
	filter := map[string]any{
		"user_id = ?": userID,
	}
	return i.List(ctx, filter, page, size)
}

func (i *itemsHistory) ListByUserIDAndReason(ctx context.Context, userID string, reason constants.BalanceReason, page, size int64) (int64, []*models.ItemsHistory, error) {
	filter := map[string]any{
		"user_id = ?": userID,
		"reason = ?":  reason,
	}
	return i.List(ctx, filter, page, size)
}

func (i *itemsHistory) ListByUserIDAndRID(ctx context.Context, userID string, rid string, page, size int64) (int64, []*models.ItemsHistory, error) {
	filter := map[string]any{
		"user_id = ?": userID,
		"rid = ?":     rid,
	}
	return i.List(ctx, filter, page, size)
}

func (i *itemsHistory) Delete(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	db := i.getDB(ctx)

	return db.WithContext(ctx).Where("id IN ?", ids).Delete(&models.ItemsHistory{}).Error
}

func (i *itemsHistory) SumChangeByUserIDAndReason(ctx context.Context, userID string, items []constants.Item, reasons ...constants.BalanceReason) (decimal.Decimal, error) {
	db := i.getDB(ctx)

	var result struct {
		Total decimal.Decimal `gorm:"column:total"`
	}

	query := db.WithContext(ctx).Model(&models.ItemsHistory{}).
		Select("COALESCE(SUM(`change`), 0) as total").
		Where("user_id = ?", userID).Where("item_id IN ?", items)

	if len(reasons) > 0 {
		query = query.Where("reason IN ?", reasons)
	}

	err := query.Scan(&result).Error
	if err != nil {
		return decimal.Zero, err
	}
	return result.Total, nil
}
