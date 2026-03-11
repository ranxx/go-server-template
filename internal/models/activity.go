package models

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/shopspring/decimal"
)

// tb
var (
	TbActivity = "activities"
)

// Activity 活动
type Activity struct {
	db.Base

	Type     constants.ActivityType `gorm:"column:type;type:varchar(64);not null;comment:活动类型"`      // 活动类型
	UserID   string                 `gorm:"column:user_id;type:varchar(64);not null;comment:用户ID"`   // 用户ID
	RID      string                 `gorm:"column:rid;type:varchar(64);not null;comment:资源ID"`       // 资源ID
	Score    int64                  `gorm:"column:score;size:64;default:0;comment:积分（如果有）"`          // 积分（如果有）
	GameType constants.GameType     `gorm:"column:game_type;type:varchar(64);comment:游戏类型"`          // 游戏类型
	ItemID   constants.Item         `gorm:"column:item_id;size:64;comment:道具ID"`                     // 物品ID（如果有）
	Balance  *decimal.Decimal       `gorm:"column:balance;type:decimal(32,18);default:0;comment:金额"` // 金额
}

// TableName ...
func (*Activity) TableName() string {
	return TbActivity
}
