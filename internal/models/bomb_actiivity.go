package models

import (
	"fmt"

	"github.com/ranxx/go-server-template/internal/db"
	"gorm.io/gorm"
)

// BombActivity 炸弹活动表
type BombActivity struct {
	db.Base

	Name    string   `gorm:"column:name;type:varchar(64);comment:活动名称"`                // 活动名称
	Enabled bool     `gorm:"column:enabled;comment:是否启用"`                              // 是否启用
	UserIds []string `gorm:"column:user_ids;type:json;serializer:json;comment:用户ID列表"` // 用户ID列表
	Total   int64    `gorm:"column:total;size:64;comment:总数"`                          // 每次送的数量
	Amount  int64    `gorm:"column:amount;size:64;comment:每个炸弹的金额"`                    // 每个炸弹的金额
	Limit   int64    `gorm:"column:limit;size:64;default:1;comment:每个炸弹允许多少人领取"`       // 每个炸弹允许多少人领取
	Period  string   `gorm:"column:period;type:varchar(64);comment:周期"`                // 可填crontab格式，也可以填IntervalSeconds 二选一
	StartAt int64    `gorm:"column:start_at;size:64;comment:活动开始时间 单位秒级时间戳"`           // 活动开始时间 单位秒级时间戳
	EndAt   int64    `gorm:"column:end_at;size:64;comment:活动结束时间 单位秒级时间戳"`             // 活动结束时间 单位秒级时间戳
	LastAt  int64    `gorm:"column:last_at;size:64;comment:上次发炸弹的时间 单位秒级时间戳"`          // 上次发炸弹的时间 单位秒级时间戳

	IntervalSeconds int64 `gorm:"-" json:"-"` // 间隔秒数，根据Period是纯数字时计算得出，不存数据库
}

// TableName 表名
func (*BombActivity) TableName() string {
	return "bomb_activities"
}

// AfterFind 查询后钩子：反序列化 RawData 到 Settle
func (b *BombActivity) AfterFind(tx *gorm.DB) error {
	if b.Period != "" {
		// 尝试解析 Period 为整数，表示间隔秒数
		var interval int64
		_, err := fmt.Sscanf(b.Period, "%d", &interval)
		if err == nil {
			b.IntervalSeconds = interval
		}
	}
	return nil
}
