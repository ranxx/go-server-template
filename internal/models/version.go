package models

import "github.com/ranxx/go-server-template/internal/db"

// Version 版本控制表
type Version struct {
	db.Base

	Version  string `gorm:"column:version;type:varchar(64);not null;comment:版本号" json:"version"`                 // 版本号，如 1.0.0
	Build    int64  `gorm:"column:build;size:64;not null;comment:构建号" json:"build"`                              // 构建号，如 100
	Skip     bool   `gorm:"column:skip;type:boolean;default:false;not null;comment:是否跳过该版本的更新" json:"skip"`      // 跳过版本不会提示用户更新
	Publish  bool   `gorm:"column:publish;type:boolean;default:false;not null;comment:是否发布该版本" json:"publish"`   // 发布版本才会提示用户更新
	Invalid  bool   `gorm:"column:invalid;type:boolean;default:false;not null;comment:是否失效" json:"invalid"`      // 失效版本不再使用
	Internal bool   `gorm:"column:internal;type:boolean;default:false;not null;comment:是否为内部版本" json:"internal"` // 内部版本不对外发布
}

// TableName ...
func (*Version) TableName() string {
	return "versions"
}
