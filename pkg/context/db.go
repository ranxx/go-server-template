package context

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/internal/db"
	"gorm.io/gorm"
)

type txdb struct{}

// WithDB 将数据库连接注入上下文
func WithDB(ctx Context, _db *gorm.DB) Context {
	return context.WithValue(ctx, txdb{}, _db)
}

// GetDB 从上下文中获取数据库连接，如果没有则返回默认数据库连接
func GetDB(ctx Context) *gorm.DB {
	if _, ok := ctx.(*gin.Context); ok {
		return GinCtxGetDB(ctx.(*gin.Context))
	}
	_db := ctx.Value(txdb{})
	if _db != nil {
		if db, ok := _db.(*gorm.DB); ok {
			return db
		}
	}
	return db.GetDefault()
}

// GinCtxWithDB 将数据库连接注入 gin.Context
func GinCtxWithDB(ctx *gin.Context, _db *gorm.DB) *gin.Context {
	ctx.Set("-gin-db-", _db)
	return ctx
}

// GinCtxGetDB 从 gin.Context 中获取数据库连接，如果没有则返回默认数据库连接
func GinCtxGetDB(ctx *gin.Context) *gorm.DB {
	_db, exists := ctx.Get("-gin-db-")
	if exists {
		if db, ok := _db.(*gorm.DB); ok {
			return db
		}
	}
	return db.GetDefault()
}

// IsTransaction 检查上下文是否在事务中
func IsTransaction(ctx Context) bool {
	_db := ctx.Value(txdb{})
	if _db != nil {
		return true
	}
	if ctx, ok := ctx.(*gin.Context); ok {
		_, exists := ctx.Get("-gin-db-")
		return exists
	}
	return _db != nil
}
