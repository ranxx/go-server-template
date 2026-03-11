package types

import "github.com/ranxx/go-server-template/internal/constants"

// AdminWalletListRequest admin wallet list request
type AdminWalletListRequest struct {
	Page      int64                `json:"page" form:"page"`             // 页码
	PageSize  int64                `json:"page_size" form:"page_size"`   // 每页数量
	Keyword   string               `json:"keyword" form:"keyword"`       // 关键词搜索
	Address   *string              `json:"address" form:"address"`       // 钱包地址
	ChainType *constants.ChainType `json:"chain_type" form:"chain_type"` // 链类型
	UserIds   []string             `json:"user_ids" form:"user_ids"`     // 用户ID 列表
}

// AdminWalletListResponse admin wallet list response
type AdminWalletListResponse struct {
	Total int64     `json:"total"` // 总数
	Items []*Wallet `json:"items"` // 列表
}

// AdminWalletDeleteRequest admin wallet delete request
type AdminWalletDeleteRequest struct {
	Ids []int64 `json:"ids" binding:"required"` // 钱包ID列表
}

// AdminWalletDeleteResponse admin wallet delete response
type AdminWalletDeleteResponse struct {
}

// AdminWalletAirdropRequest admin wallet airdrop request
type AdminWalletAirdropRequest struct {
	ID        int64               `json:"id" binding:"required"`         // 钱包ID列表
	ChainType constants.ChainType `json:"chain_type" binding:"required"` // ethereum, megaeth
	CoinType  constants.CoinType  `json:"coin_type" binding:"required"`  // USDM
}

// AdminWalletAirdropResponse admin wallet airdrop response
type AdminWalletAirdropResponse struct {
}
