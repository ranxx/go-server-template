package dao

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IWallet interface
type IWallet interface {
	// Get 通过 ID 获取钱包
	Get(ctx context.Context, id int64) (*models.Wallet, error)

	// GetByAddress 通过地址获取钱包
	GetByAddress(ctx context.Context, address string) (*models.Wallet, error)

	// GetByPrivyID 通过 PrivyID 获取钱包
	GetByPrivyID(ctx context.Context, privyID string) (*models.Wallet, error)

	// GetByUserID 通过 UserID 获取钱包列表
	GetByUserID(ctx context.Context, userID string) ([]*models.Wallet, error)

	// GetByUserIDAndChainType 通过 UserID 和链类型获取钱包
	GetByUserIDAndChainType(ctx context.Context, userID string, chainType constants.ChainType) (*models.Wallet, error)

	// Create 创建钱包
	Create(ctx context.Context, wallet *models.Wallet) error

	// Update 更新钱包
	Update(ctx context.Context, id int64, version int64, updates map[string]any) error

	// Delete 删除钱包
	Delete(ctx context.Context, ids ...int64) error

	// List 获取钱包列表
	List(ctx context.Context, filter map[string]interface{}, page, size int64) ([]*models.Wallet, int64, error)

	// GetVersion 获取版本号
	GetVersion(ctx context.Context, id int64) (int64, error)
}

var (
	_wallet IWallet = &wallet{}
)

type wallet struct {
}

// GetWallet get wallet dao
func GetWallet() IWallet {
	if _wallet != nil {
		return _wallet
	}
	_wallet = &wallet{}
	return _wallet
}

func (w *wallet) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (w *wallet) Get(ctx context.Context, id int64) (*models.Wallet, error) {
	db := w.getDB(ctx)

	var wallet models.Wallet

	err := db.WithContext(ctx).Model(&models.Wallet{}).Where("id = ?", id).First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrWalletNotFound)
	}

	return &wallet, nil
}

func (w *wallet) GetByAddress(ctx context.Context, address string) (*models.Wallet, error) {
	db := w.getDB(ctx)

	var wallet models.Wallet

	err := db.WithContext(ctx).Model(&models.Wallet{}).Where("address = ?", address).First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrWalletNotFound)
	}

	return &wallet, nil
}

func (w *wallet) GetByPrivyID(ctx context.Context, privyID string) (*models.Wallet, error) {
	db := w.getDB(ctx)

	var wallet models.Wallet

	err := db.WithContext(ctx).Model(&models.Wallet{}).Where("privy_id = ?", privyID).First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrWalletNotFound)
	}

	return &wallet, nil
}

func (w *wallet) GetByUserID(ctx context.Context, userID string) ([]*models.Wallet, error) {
	db := w.getDB(ctx)

	var wallets []*models.Wallet

	err := db.WithContext(ctx).Model(&models.Wallet{}).Where("user_id = ?", userID).Find(&wallets).Error
	if err != nil {
		return nil, err
	}

	return wallets, nil
}

func (w *wallet) GetByUserIDAndChainType(ctx context.Context, userID string, chainType constants.ChainType) (*models.Wallet, error) {
	db := w.getDB(ctx)

	var wallet models.Wallet

	err := db.WithContext(ctx).Model(&models.Wallet{}).
		Where("user_id = ? AND chain_type = ?", userID, chainType).
		First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrWalletNotFound)
	}

	return &wallet, nil
}

func (w *wallet) Create(ctx context.Context, wallet *models.Wallet) error {
	db := w.getDB(ctx)

	err := db.WithContext(ctx).Create(wallet).Error
	if err != nil {
		return err
	}

	return nil
}

func (w *wallet) Update(ctx context.Context, id int64, version int64, updates map[string]any) error {
	db := w.getDB(ctx)

	updates["version"] = gorm.Expr("version + 1")

	result := db.WithContext(ctx).Model(&models.Wallet{}).
		Where("id = ? AND version = ?", id, version).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.NewCode(errors.ErrVersionMismatch)
	}

	return nil
}

func (w *wallet) Delete(ctx context.Context, ids ...int64) error {
	db := w.getDB(ctx)

	err := db.WithContext(ctx).Model(&models.Wallet{}).Where("id in ?", ids).Delete(nil).Error
	if err != nil {
		return err
	}

	return nil
}

func (w *wallet) List(ctx context.Context, filter map[string]interface{}, page, size int64) ([]*models.Wallet, int64, error) {
	query := w.getDB(ctx)

	var wallets []*models.Wallet
	var total int64

	query = query.WithContext(ctx).Model(&models.Wallet{})

	// 应用过滤条件
	for k, v := range filter {
		switch vs := v.(type) {
		case nil:
			query = query.Where(k)
		case []interface{}:
			query = query.Where(k, vs...)
		default:
			query = query.Where(k, v)
		}
	}

	// 获取总数
	var err error
	if len(filter) == 0 {
		err = w.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'wallets'").Scan(&total).Error
	} else {
		err = query.Count(&total).Error
	}

	if err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return wallets, total, nil
	}

	// 分页查询
	if err := db.Pager(query.Order("id desc"), page, size).Find(&wallets).Error; err != nil {
		return nil, 0, err
	}

	return wallets, total, nil
}

func (w *wallet) GetVersion(ctx context.Context, id int64) (int64, error) {
	db := w.getDB(ctx)

	var wallet models.Wallet

	err := db.WithContext(ctx).Model(&models.Wallet{}).
		Select("version").
		Where("id = ?", id).
		First(&wallet).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		return 0, err
	}

	if err == gorm.ErrRecordNotFound {
		return 0, errors.NewCode(errors.ErrWalletNotFound)
	}

	return wallet.Version, nil
}
