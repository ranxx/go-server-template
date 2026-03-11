package types

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/shopspring/decimal"
)

// Wallet 钱包模型
type Wallet struct {
	ID            int64               `json:"id"`
	UserID        string              `json:"user_id,omitempty"`
	Address       string              `json:"address"`
	ChainType     constants.ChainType `json:"chain_type"`
	CanAirdrop    bool                `json:"can_airdrop,omitempty"`     // 是否可以领取空投
	LastAirdropAt int64               `json:"last_airdrop_at,omitempty"` // 上一次领取空投时间
	Total         *decimal.Decimal    `json:"total,omitempty"`
	Balances      []*BalanceItem      `json:"balances,omitempty"`
	CreatedAt     int64               `json:"created_at"` // 创建时间 Unix 时间戳（秒）
}

// BalanceItem balance item
type BalanceItem struct {
	Chain         constants.ChainType        `json:"chain"`
	Asset         constants.CoinType         `json:"asset"` // coin type
	DisplayValues map[string]decimal.Decimal `json:"display_values"`
}

// WalletCreateRequest 钱包创建请求
type WalletCreateRequest struct {
	ChainType constants.ChainType `json:"chain_type" binding:"required"`
}

// WalletCreateResponse 钱包创建响应
type WalletCreateResponse struct {
	Wallet *Wallet `json:"item"`
}

// WalletListRequest 钱包列表请求
type WalletListRequest struct {
	ChainType constants.ChainType `form:"chain_type"`
}

// WalletListResponse 钱包列表响应
type WalletListResponse struct {
	Wallets []*Wallet    `json:"wallets,omitempty"`
	Items   models.Items `json:"items,omitempty"`
}

// WalletAirdropRequest 领取空投奖励请求
type WalletAirdropRequest struct {
	Address   string              `json:"address" binding:"required"`
	ChainType constants.ChainType `json:"chain_type" binding:"required"`
	Skip      bool                `json:"-"`
}

// WalletAirdropResponse 领取空投奖励响应
type WalletAirdropResponse struct {
	TxID    string `json:"tx_id"`
	Success bool   `json:"success"`
}

// WalletDepositRequest 充值
type WalletDepositRequest struct {
	Address   string              `json:"address" binding:"required"`
	ChainType constants.ChainType `json:"chain_type" binding:"required"`
	Amount    decimal.Decimal     `json:"amount" binding:"required"`
	Token     string              `json:"token" binding:"required"`        // privy user jwt token
	Item      constants.Item      `json:"balance_type" binding:"required"` // 充值到的余额类型
}

// WalletDepositResponse 充值响应
type WalletDepositResponse struct {
	Link string `json:"link"`
	WalletListResponse
}

// WalletTransferRequest 转账请求
type WalletTransferRequest struct {
	Address   string              `json:"address" binding:"required"`
	ChainType constants.ChainType `json:"chain_type" binding:"required"`
	Amount    decimal.Decimal     `json:"amount" binding:"required"`
	Token     string              `json:"token" binding:"required"` // privy user jwt token
	ToUserID  string              `json:"to_user_id" binding:"required"`
}

// WalletTransferResponse 转账响应
type WalletTransferResponse struct {
	Link string `json:"link"`
	WalletListResponse
}

// WalletRewardRequest 钱包奖励请求
type WalletRewardRequest struct {
	Amount   decimal.Decimal
	Chain    constants.ChainType
	Coin     constants.CoinType
	Reason   constants.BalanceReason
	GameType constants.GameType
}
