package models

import (
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
)

// Wallet 钱包
type Wallet struct {
	db.Base

	PrivyID       string                   `gorm:"column:privy_id;type:varchar(128);unique;not null;comment:Privy用户ID" json:"privy_id"`
	UserID        string                   `gorm:"column:user_id;type:varchar(64);index;not null;comment:用户ID" json:"user_id"`
	Address       string                   `gorm:"column:address;type:varchar(128);unique;not null;comment:钱包地址" json:"address"`
	ChainType     constants.ChainType      `gorm:"column:chain_type;type:varchar(64);not null;comment:链类型" json:"chain_type"`
	Provider      constants.WalletProvider `gorm:"column:provider;type:varchar(64);not null;comment:钱包提供方" json:"provider"`
	LastAirdropAt int64                    `gorm:"column:last_airdrop_at;size:64;default:0;comment:上次空投领取时间，时间戳，秒" json:"last_airdrop_at"`
	Version       int64                    `gorm:"column:version;type:bigint;default:1;comment:版本号" json:"version"`
}

// TableName ...
func (*Wallet) TableName() string {
	return "wallets"
}
