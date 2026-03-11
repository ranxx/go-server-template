package models

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/shopspring/decimal"
)

// Bomb 炸弹模型
type Bomb struct {
	db.BaseV2

	HashID     string              `gorm:"column:hash_id;type:varchar(128);uniqueIndex;not null;comment:炸弹哈希ID"`
	UserID     string              `gorm:"column:user_id;type:varchar(64);index:idx_user_id;not null;comment:用户ID"`
	Amount     *decimal.Decimal    `gorm:"column:amount;type:decimal(40,18);not null;comment:炸弹总金额"`
	Pay        *decimal.Decimal    `gorm:"column:pay;type:decimal(40,18);not null;comment:支付金额"`
	Total      int64               `gorm:"column:total;type:bigint;not null;comment:炸弹总人数"`
	GameType   constants.GameType  `gorm:"column:game_type;type:varchar(32);not null;comment:游戏类型"`
	TxID       string              `gorm:"column:tx_id;type:varchar(128);comment:交易ID"`
	PayType    constants.PayType   `gorm:"column:pay_type;type:int;not null;comment:支付类型"`
	ChainType  constants.ChainType `gorm:"column:chain_type;type:varchar(32);comment:链类型"`
	CoinType   constants.CoinType  `gorm:"column:coin_type;type:varchar(32);comment:币种类型"`
	ActivityID int64               `gorm:"column:activity_id;type:bigint;comment:活动ID"`

	Grab int64 `gorm:"-" json:"grab"` // 已抢人数
}

// TableName 表名
func (b *Bomb) TableName() string {
	return "bombs"
}

// IsNewUserOnly check if bomb is for new user only
func (b *Bomb) IsNewUserOnly() bool {
	return b.ActivityID > 0
}
