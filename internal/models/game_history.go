package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// GameHistory 游戏历史记录
type GameHistory struct {
	db.Base

	Name          string               `json:"name" gorm:"column:name;size:255;not null;comment:游戏名称"`
	Type          constants.GameType   `json:"type" gorm:"column:type;size:64;not null;comment:游戏类型"`
	Status        constants.GameStatus `json:"status" gorm:"column:status;size:64;not null;comment:游戏状态"`
	UserIds       Slice[string]        `json:"user_ids" gorm:"column:user_ids;type:json;serializer:json;comment:参与用户ID列表"`
	Owner         string               `json:"owner" gorm:"column:owner;type:varchar(64);not null;comment:房主ID"`
	TransactionID string               `json:"transaction_id" gorm:"column:transaction_id;size:64;comment:交易ID"`
	RawData       string               `json:"raw_data" gorm:"column:raw_data;type:text;comment:游戏原始数据"`
	Finish        bool                 `json:"finish" gorm:"column:finish;type:boolean;default:false;comment:是否完成"`
	Extra         *GameExtra           `json:"extra" gorm:"column:extra;type:json;comment:额外数据"`
	Settle        any                  `json:"-" gorm:"-"`
}

// TableName 获取表名
func (*GameHistory) TableName() string {
	return "game_histories"
}

// GameExtra 游戏余额种类
type GameExtra struct {
	Match bool `json:"match" gorm:"match"` // 是否为匹配模式
}

// Value 实现 driver.Valuer 接口，序列化 GameExtra 为 JSON
func (g *GameExtra) Value() (driver.Value, error) {
	return json.Marshal(g)
}

// Scan 实现 sql.Scanner 接口，反序列化 JSON 为 GameExtra
func (g *GameExtra) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal GameExtra value: %v", value)
	}
	return json.Unmarshal(bytes, g)
}

// GameCoin 游戏币种
type GameCoin struct {
	Select int64 `json:"select"` // 选择方式 1: 正 0: 反
	Result int64 `json:"result"` // 结果 1: 正 0: 反
	Win    bool  `json:"win"`    // 是否赢
}

// GameTurntableSingle 单人轮盘
type GameTurntableSingle struct {
	Select      decimal.Decimal `json:"select"`       // 选择金额
	SuccessRate int64           `json:"success_rate"` // 成功率
	Result      bool            `json:"result"`       // 结果
}

// GameTurntableV1 游戏转盘 v1
type GameTurntableV1 struct {
	Winers []string `json:"winers"` // 赢的用户ID列表
	Loser  string   `json:"loser"`  // 输的用户ID
}

// GameGameTypeTimbermanRank 伐木游戏排名数据
type GameGameTypeTimbermanRank struct {
	UserID string `json:"user_id"` // 用户ID
	Score  int64  `json:"score"`   // 分数
	Finish int64  `json:"finish"`  // 完成时间，秒
}

// GameGameTypeTimberman 伐木游戏类型数据
type GameGameTypeTimberman struct {
	Match bool                         `json:"match"` // 是否为匹配模式
	Ranks []*GameGameTypeTimbermanRank `json:"ranks"` // 排名列表
}

// BeforeCreate 创建前钩子：序列化 Settle 到 RawData
func (gh *GameHistory) BeforeCreate(tx *gorm.DB) error {
	return gh.serializeSettle()
}

// BeforeSave 保存前钩子：序列化 Settle 到 RawData
func (gh *GameHistory) BeforeSave(tx *gorm.DB) error {
	return gh.serializeSettle()
}

// AfterFind 查询后钩子：反序列化 RawData 到 Settle
func (gh *GameHistory) AfterFind(tx *gorm.DB) error {
	return gh.deserializeRawData()
}

// serializeSettle 序列化 Settle 字段到 RawData
func (gh *GameHistory) serializeSettle() error {
	if gh.Settle != nil {
		data, err := json.Marshal(gh.Settle)
		if err != nil {
			return err
		}
		gh.RawData = string(data)
	}
	return nil
}

// deserializeRawData 反序列化 RawData 到 Settle
func (gh *GameHistory) deserializeRawData() error {
	if gh.RawData == "" {
		return nil
	}
	// 根据游戏类型反序列化到不同的结构体
	switch gh.Type {
	case constants.GameTypeTurnTable:
		gh.Settle = &GameTurntableV1{}
		json.Unmarshal([]byte(gh.RawData), gh.Settle)
	case constants.GameTypeTurnTableSingle:
		gh.Settle = &GameTurntableSingle{}
		json.Unmarshal([]byte(gh.RawData), gh.Settle)
	case constants.GameTypeCoin:
		gh.Settle = &GameCoin{}
		json.Unmarshal([]byte(gh.RawData), gh.Settle)
	case constants.GameTypeTimberman:
		gh.Settle = &GameGameTypeTimberman{}
		json.Unmarshal([]byte(gh.RawData), gh.Settle)
	}
	return nil
}
