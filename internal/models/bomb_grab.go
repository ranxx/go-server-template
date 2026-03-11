package models

import (
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/shopspring/decimal"
)

// BombGrab 炸弹抢模型
type BombGrab struct {
	db.BaseV2

	BombID string           `gorm:"column:bomb_id;type:varchar(64);index:idx_bomb_id;not null;comment:炸弹ID"`
	UserID string           `gorm:"column:user_id;type:varchar(64);index:idx_user_id;not null;comment:用户ID"`
	Amount *decimal.Decimal `gorm:"column:amount;type:decimal(40,18);not null;comment:抢到金额"`
	Win    *bool            `gorm:"column:win;type:boolean;default:null;comment:是否中奖"`
}

// TableName 表名
func (b *BombGrab) TableName() string {
	return "bomb_grabs"
}
