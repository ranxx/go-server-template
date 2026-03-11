package models

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/shopspring/decimal"
)

// ItemsHistory 道具变动历史
type ItemsHistory struct {
	db.Base

	UserID string                  `gorm:"column:user_id;type:varchar(64);not null;index:idx_user_id,priority:1;comment:用户ID" json:"user_id"`
	Change decimal.Decimal         `gorm:"column:change;type:decimal(36,18);not null;comment:道具变动值" json:"change"`
	Reason constants.BalanceReason `gorm:"column:reason;size:64;not null;comment:变动原因" json:"reason"`
	ItemID constants.Item          `gorm:"column:item_id;size:64;not null;comment:道具ID" json:"item_id"`
	RID    string                  `gorm:"column:rid;type:varchar(64);not null;comment:资源ID" json:"rid"`
}

// TableName items_histories
func (*ItemsHistory) TableName() string {
	return "items_histories"
}
