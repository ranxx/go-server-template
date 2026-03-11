package db

import (
	"gorm.io/gorm"
)

type DB struct {
	*gorm.DB
}

// type gormTx struct {
// }

// // CtxWithGormTx creates a new context with the given GORM transaction
// func CtxWithGormTx(ctx context.Context, tx *gorm.DB) context.Context {
// 	return context.WithValue(ctx, gormTx{}, tx)
// }

// // GetGormTxFromCtx retrieves the GORM transaction from the context
// func GetGormTxFromCtx(ctx context.Context) *gorm.DB {
// 	if tx, ok := ctx.Value(gormTx{}).(*gorm.DB); ok {
// 		return tx
// 	}
// 	return nil
// }

// // GetGormTxOrDefaultFromCtx retrieves the GORM transaction from the context or returns the default Postgres DB
// func GetGormTxOrDefaultFromCtx(ctx context.Context) *gorm.DB {
// 	if tx, ok := ctx.Value(gormTx{}).(*gorm.DB); ok {
// 		return tx
// 	}
// 	return GetDefault()
// }
