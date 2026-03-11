package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/shopspring/decimal"
)

// Bomb 炸弹模型
type Bomb struct {
	ID         string              `json:"id"`
	HashID     string              `json:"hash_id,omitempty"`
	UserID     string              `json:"user_id,omitempty"`
	Pay        decimal.Decimal     `json:"pay,omitempty"`
	Amount     decimal.Decimal     `json:"amount"`
	PayType    constants.PayType   `json:"pay_type"` // 支付类型
	Total      int64               `json:"total"`
	Grab       int64               `json:"grab"` // 已抢人数
	GameType   constants.GameType  `json:"game_type"`
	CreatedAt  int64               `json:"created_at"` // 创建时间 Unix 时间戳（秒）
	Link       string              `json:"link,omitempty"`
	TxID       string              `json:"tx_id,omitempty"`
	ChainType  constants.ChainType `json:"chain_type,omitempty"`
	CoinType   constants.CoinType  `json:"coin_type,omitempty"`
	ActivityID int64               `json:"activity_id,omitempty"`

	User *models.UserSimple `json:"user,omitempty"` // 发布者信息
}

// BombCreateRequest 炸弹创建请求
type BombCreateRequest struct {
	Amount   decimal.Decimal    `json:"amount" binding:"required"`    // 投掷金额
	Total    int64              `json:"total" binding:"required"`     // 总人数
	GameType constants.GameType `json:"game_type" binding:"required"` // 游戏类型，默认 6-炸弹兔
	// ChainType constants.ChainType `json:"chain_type" binding:"required"` // 链类型 钱包 chain_type 字段
	// CoinType  constants.CoinType  `json:"coin_type" binding:"required"`  // 币种类型 钱包 asset 字段
	// Token     string              `json:"token" binding:"required"`      // privy token
}

// BombCreateResponse 炸弹创建响应
type BombCreateResponse struct {
	ID   string `json:"id"`   // 炸弹游戏ID
	Link string `json:"link"` // 游戏链接
}

// BombGrabRequest 炸弹抢请求
type BombGrabRequest struct {
	ID string `json:"id" binding:"required"` // 炸弹游戏ID
}

// BombGrabResponse 炸弹抢响应
type BombGrabResponse struct {
	Success bool            `json:"success"` // 是否抢到炸弹
	Win     bool            `json:"win"`     // 是否中奖
	Amount  decimal.Decimal `json:"amount"`  // 中奖金额
}

// BombGetRequest 炸弹获取请求
type BombGetRequest struct {
	ID   string `json:"id" form:"id"`     // 炸弹游戏ID
	Hash string `json:"hash" form:"hash"` // 炸弹游戏Hash id
}

// BombGetResponse 炸弹获取响应
type BombGetResponse struct {
	Item  *Bomb              `json:"item"`
	Owner *models.UserSimple `json:"owner,omitempty"` // 炸弹拥有者信息
}

// BombListRequest 炸弹列表请求
type BombListRequest struct {
	Page int64 `json:"page" form:"page" binding:"omitempty,gte=0"`
	Size int64 `json:"size" form:"size" binding:"omitempty,gt=0"`
}

// BombListResponse 炸弹列表响应
type BombListResponse struct {
	Total int64   `json:"total"`
	Items []*Bomb `json:"items"`
}

// BombResultRequest 炸弹结果请求
type BombResultRequest struct {
	ID   string `json:"id" form:"id" binding:"required"` // 炸弹游戏ID
	Page int64  `json:"page" form:"page" binding:"omitempty,gte=0"`
	Size int64  `json:"size" form:"size" binding:"omitempty,gt=0"`
}

// BombResultItem 炸弹结果项
type BombResultItem struct {
	ID        string             `json:"id"`
	BombID    string             `json:"bomb_id,omitempty"`
	UserID    string             `json:"user_id,omitempty"`
	User      *models.UserSimple `json:"user"`
	Amount    decimal.Decimal    `json:"amount"`     // 玩家获得金额，未中奖为0
	Win       bool               `json:"win"`        // 是否赢得炸弹
	CreatedAt int64              `json:"created_at"` // 参与时间戳
}

// BombResultResponse 炸弹结果响应
type BombResultResponse struct {
	Total int64             `json:"total"`
	Items []*BombResultItem `json:"items"`
}
