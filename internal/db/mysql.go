package db

import (
	"time"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/pkg/log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var mysqlDB *gorm.DB
var debugMysqlDB *gorm.DB
var mysqlDebug bool

// InitMysql 初始化
func InitMysql(rc config.Mysql) {
	var err error
	mysqlDB, err = gorm.Open(mysql.Open(rc.Dsn), &gorm.Config{CreateBatchSize: 500})
	if err != nil {
		log.Logrus().Panic("数据库链接错误")
	}
	sqlDB, _ := mysqlDB.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(59 * time.Second)
	debugMysqlDB = mysqlDB.Debug()
}

// GetMysql ...
func GetMysql() *gorm.DB {
	if mysqlDebug {
		return debugMysqlDB
	}
	return mysqlDB
}

// SetMysqlDebug ...
func SetMysqlDebug(ok bool) {
	mysqlDebug = ok
}

// TxCommit 事务提交回滚defer
func TxCommit(tx *gorm.DB, err *error) {
	/**
	 * tx，事务db
	 * err 传递err的指针值
	 */
	if r := recover(); r != nil {
		tx.Rollback()
		panic(r)
	}
	if err != nil && (*err) != nil {
		tx.Rollback()
		return
	}
	commonErr := tx.Commit().Error
	if commonErr != nil {
		tx.Rollback()
		if err != nil {
			(*err) = commonErr
		}
	}
}
