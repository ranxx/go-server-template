package dao

import (
	"fmt"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// IGameHistory interface
type IGameHistory interface {
	// 基础 CRUD 操作
	Get(ctx context.Context, id int64) (*models.GameHistory, error)
	GetByTransactionID(ctx context.Context, transactionID string) (*models.GameHistory, error)
	Create(ctx context.Context, gameHistory *models.GameHistory) error
	Update(ctx context.Context, id, version int64, updates map[string]any) error
	Delete(ctx context.Context, ids ...int64) error

	// 列表查询
	List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.GameHistory, error)
	ListByUserID(ctx context.Context, userID string, page, size int64) (int64, []*models.GameHistory, error)
	ListByOwner(ctx context.Context, ownerID string, page, size int64) (int64, []*models.GameHistory, error)
	ListByType(ctx context.Context, gameType constants.GameType, page, size int64) (int64, []*models.GameHistory, error)
	ListByStatus(ctx context.Context, status string, page, size int64) (int64, []*models.GameHistory, error)

	// 统计查询
	CountByUserID(ctx context.Context, userID string) (int64, error)
	CountByOwner(ctx context.Context, ownerID string) (int64, error)
	CountByType(ctx context.Context, gameType constants.GameType) (int64, error)
	SumAmountByUserID(ctx context.Context, userID string) (decimal.Decimal, error)
	SumAmountByOwner(ctx context.Context, ownerID string) (decimal.Decimal, error)

	// 业务方法
	GetUserGameStats(ctx context.Context, userID string) (*UserGameStats, error)
	GetRecentGamesByUser(ctx context.Context, userID string, size int64) ([]*models.GameHistory, error)
	UpdateStatus(ctx context.Context, id, version int64, status string) error
	UpdateSettle(ctx context.Context, id, version int64, settle any) error
}

// UserGameStats 用户游戏统计
type UserGameStats struct {
	TotalGames   int64           `json:"total_games"`   // 总游戏数
	WinGames     int64           `json:"win_games"`     // 胜利游戏数
	TotalAmount  decimal.Decimal `json:"total_amount"`  // 总金额
	WinAmount    decimal.Decimal `json:"win_amount"`    // 胜利金额
	WinRate      float64         `json:"win_rate"`      // 胜率
	ProfitAmount decimal.Decimal `json:"profit_amount"` // 盈利金额
}

var (
	_gameHistory IGameHistory = &gameHistory{}
)

type gameHistory struct {
}

// GetGameHistory get game history dao
func GetGameHistory() IGameHistory {
	if _gameHistory != nil {
		return _gameHistory
	}
	_gameHistory = &gameHistory{}
	return _gameHistory
}

func (gh *gameHistory) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

// Get 根据ID获取游戏历史记录
func (gh *gameHistory) Get(ctx context.Context, id int64) (*models.GameHistory, error) {
	db := gh.getDB(ctx)

	var gameHistory models.GameHistory
	err := db.WithContext(ctx).Model(&models.GameHistory{}).Where("id = ?", id).First(&gameHistory).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrGameHistoryNotFound)
	}

	return &gameHistory, nil
}

// GetByTransactionID 根据交易ID获取游戏历史记录
func (gh *gameHistory) GetByTransactionID(ctx context.Context, transactionID string) (*models.GameHistory, error) {
	db := gh.getDB(ctx)

	var gameHistory models.GameHistory
	err := db.WithContext(ctx).Model(&models.GameHistory{}).Where("transaction_id = ?", transactionID).First(&gameHistory).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrGameHistoryNotFound)
	}

	return &gameHistory, nil
}

// Create 创建游戏历史记录
func (gh *gameHistory) Create(ctx context.Context, gameHistory *models.GameHistory) error {
	db := gh.getDB(ctx)
	return db.WithContext(ctx).Create(gameHistory).Error
}

// Update 更新游戏历史记录
func (gh *gameHistory) Update(ctx context.Context, id, version int64, updates map[string]any) error {
	db := gh.getDB(ctx)

	updates["version"] = version + 1

	ret := db.WithContext(ctx).Model(&models.GameHistory{}).Where("id = ? and version = ?", id, version).Updates(updates)
	if ret.Error != nil {
		return ret.Error
	}
	if ret.RowsAffected == 0 {
		return errors.NewCode(errors.ErrGameHistoryNotFound)
	}
	return nil
}

// Delete 删除游戏历史记录
func (gh *gameHistory) Delete(ctx context.Context, ids ...int64) error {
	if len(ids) <= 0 {
		return nil
	}
	db := gh.getDB(ctx)
	return db.WithContext(ctx).Model(&models.GameHistory{}).Where("id IN ?", ids).Delete(nil).Error
}

// List 分页查询游戏历史记录
func (gh *gameHistory) List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.GameHistory, error) {
	query := gh.getDB(ctx)

	var gameHistories []*models.GameHistory
	var count int64

	query = query.WithContext(ctx).Model(&models.GameHistory{})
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
	// 	err = gh.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'game_histories'").Scan(&count).Error
	// } else {
	// }
	err = query.Count(&count).Error
	if err != nil {
		return 0, nil, err
	}

	if count <= 0 {
		return count, gameHistories, nil
	}

	err = db.Pager(query.Order("created_at DESC"), page, size).Find(&gameHistories).Error
	if err != nil {
		return 0, nil, err
	}
	return count, gameHistories, nil
}

// ListByUserID 根据用户ID分页查询游戏历史记录
func (gh *gameHistory) ListByUserID(ctx context.Context, userID string, page, size int64) (int64, []*models.GameHistory, error) {
	_db := gh.getDB(ctx)

	var gameHistories []*models.GameHistory
	var count int64

	_db = _db.WithContext(ctx).Model(&models.GameHistory{}).Where("JSON_CONTAINS(user_ids, ?)", fmt.Sprintf(`"%s"`, userID))

	err := _db.Count(&count).Error
	if err != nil {
		return 0, nil, err
	}
	if count == 0 {
		return 0, gameHistories, nil
	}

	err = db.Pager(_db.Order("created_at DESC"), page, size).Find(&gameHistories).Error
	if err != nil {
		return 0, nil, err
	}
	return count, gameHistories, nil
}

// ListByOwner 根据房主ID分页查询游戏历史记录
func (gh *gameHistory) ListByOwner(ctx context.Context, ownerID string, page, size int64) (int64, []*models.GameHistory, error) {
	_db := gh.getDB(ctx)

	var gameHistories []*models.GameHistory
	var count int64

	_db = _db.WithContext(ctx).Model(&models.GameHistory{}).Where("owner = ?", ownerID)

	err := _db.Count(&count).Error
	if err != nil {
		return 0, nil, err
	}

	if count == 0 {
		return 0, gameHistories, nil
	}

	err = db.Pager(_db.Order("created_at DESC"), page, size).Find(&gameHistories).Error
	if err != nil {
		return 0, nil, err
	}
	return count, gameHistories, nil
}

// ListByType 根据游戏类型分页查询游戏历史记录
func (gh *gameHistory) ListByType(ctx context.Context, gameType constants.GameType, page, size int64) (int64, []*models.GameHistory, error) {
	_db := gh.getDB(ctx)

	var gameHistories []*models.GameHistory
	var count int64

	_db = _db.WithContext(ctx).Model(&models.GameHistory{}).Where("type = ?", gameType)

	err := _db.Count(&count).Error
	if err != nil {
		return 0, nil, err
	}

	if count == 0 {
		return 0, gameHistories, nil
	}

	err = db.Pager(_db.Order("created_at DESC"), page, size).Find(&gameHistories).Error
	if err != nil {
		return 0, nil, err
	}
	return count, gameHistories, nil
}

// ListByStatus 根据游戏状态分页查询游戏历史记录
func (gh *gameHistory) ListByStatus(ctx context.Context, status string, page, size int64) (int64, []*models.GameHistory, error) {
	_db := gh.getDB(ctx)

	var gameHistories []*models.GameHistory
	var count int64

	_db = _db.WithContext(ctx).Model(&models.GameHistory{}).Where("status = ?", status)

	err := _db.Count(&count).Error
	if err != nil {
		return 0, nil, err
	}

	if count == 0 {
		return 0, gameHistories, nil
	}

	err = db.Pager(_db.Order("created_at DESC"), page, size).Find(&gameHistories).Error
	if err != nil {
		return 0, nil, err
	}
	return count, gameHistories, nil
}

// CountByUserID 统计用户参与的游戏数量
func (gh *gameHistory) CountByUserID(ctx context.Context, userID string) (int64, error) {
	db := gh.getDB(ctx)

	var count int64
	err := db.WithContext(ctx).Model(&models.GameHistory{}).Where("JSON_CONTAINS(user_ids, ?)", fmt.Sprintf(`"%s"`, userID)).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

// CountByOwner 统计房主创建的游戏数量
func (gh *gameHistory) CountByOwner(ctx context.Context, ownerID string) (int64, error) {
	db := gh.getDB(ctx)

	var count int64
	err := db.WithContext(ctx).Model(&models.GameHistory{}).Where("owner = ?", ownerID).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

// CountByType 统计指定类型的游戏数量
func (gh *gameHistory) CountByType(ctx context.Context, gameType constants.GameType) (int64, error) {
	db := gh.getDB(ctx)

	var count int64
	err := db.WithContext(ctx).Model(&models.GameHistory{}).Where("type = ?", gameType).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

// SumAmountByUserID 统计用户参与游戏的总金额
func (gh *gameHistory) SumAmountByUserID(ctx context.Context, userID string) (decimal.Decimal, error) {
	db := gh.getDB(ctx)

	var result struct {
		Total decimal.Decimal `gorm:"column:total"`
	}

	err := db.WithContext(ctx).Model(&models.GameHistory{}).
		Select("COALESCE(SUM(total_amount), 0) as total").
		Where("JSON_CONTAINS(user_ids, ?)", fmt.Sprintf(`"%s"`, userID)).
		Scan(&result).Error
	if err != nil {
		return decimal.Zero, err
	}
	return result.Total, nil
}

// SumAmountByOwner 统计房主创建游戏的总金额
func (gh *gameHistory) SumAmountByOwner(ctx context.Context, ownerID string) (decimal.Decimal, error) {
	db := gh.getDB(ctx)

	var result struct {
		Total decimal.Decimal `gorm:"column:total"`
	}

	err := db.WithContext(ctx).Model(&models.GameHistory{}).
		Select("COALESCE(SUM(total_amount), 0) as total").
		Where("owner = ?", ownerID).
		Scan(&result).Error
	if err != nil {
		return decimal.Zero, err
	}
	return result.Total, nil
}

// GetUserGameStats 获取用户游戏统计信息
func (gh *gameHistory) GetUserGameStats(ctx context.Context, userID string) (*UserGameStats, error) {
	db := gh.getDB(ctx)

	var stats UserGameStats

	// 统计总游戏数和总金额
	var result struct {
		TotalGames  int64           `gorm:"column:total_games"`
		TotalAmount decimal.Decimal `gorm:"column:total_amount"`
	}

	err := db.WithContext(ctx).Model(&models.GameHistory{}).
		Select("COUNT(*) as total_games, COALESCE(SUM(total_amount), 0) as total_amount").
		Where("JSON_CONTAINS(user_ids, ?)", fmt.Sprintf(`"%s"`, userID)).
		Scan(&result).Error
	if err != nil {
		return nil, err
	}

	stats.TotalGames = result.TotalGames
	stats.TotalAmount = result.TotalAmount

	// TODO: 这里需要根据具体的游戏逻辑来计算胜利数和胜利金额
	// 由于不同游戏类型的胜利判断逻辑不同，这里暂时设置为 0
	// 实际使用时需要根据 raw_data 中的 settle 数据来判断
	stats.WinGames = 0
	stats.WinAmount = decimal.Zero

	// 计算胜率
	if stats.TotalGames > 0 {
		stats.WinRate = float64(stats.WinGames) / float64(stats.TotalGames)
	}

	// 计算盈利金额（这里简化处理，实际需要根据业务逻辑计算）
	stats.ProfitAmount = stats.WinAmount.Sub(stats.TotalAmount)

	return &stats, nil
}

// GetRecentGamesByUser 获取用户最近的游戏记录
func (gh *gameHistory) GetRecentGamesByUser(ctx context.Context, userID string, size int64) ([]*models.GameHistory, error) {
	db := gh.getDB(ctx)

	var gameHistories []*models.GameHistory
	err := db.WithContext(ctx).Model(&models.GameHistory{}).
		Where("JSON_CONTAINS(user_ids, ?)", fmt.Sprintf(`"%s"`, userID)).
		Order("created_at DESC").
		Limit(int(size)).
		Find(&gameHistories).Error
	if err != nil {
		return nil, err
	}
	return gameHistories, nil
}

// UpdateStatus 更新游戏状态
func (gh *gameHistory) UpdateStatus(ctx context.Context, id, version int64, status string) error {
	return gh.Update(ctx, id, version, map[string]any{"status": status})
}

// UpdateSettle 更新游戏结算信息
func (gh *gameHistory) UpdateSettle(ctx context.Context, id, version int64, settle any) error {
	return gh.Update(ctx, id, version, map[string]any{"settle": settle})
}
