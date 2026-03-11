package migrate

import (
	"flag"

	"github.com/ranxx/go-server-template/internal/models"
	"gorm.io/gorm"
)

var (
	skipMigrate = flag.Bool("skip-migrate", false, "skip migrate")
)

// Init 迁移表
func Init(_db *gorm.DB) {
	if !*skipMigrate {
		panicE(_db.AutoMigrate(&models.User{}))
		panicE(_db.AutoMigrate(&models.GameHistory{}))
		panicE(_db.AutoMigrate(&models.Invite{}))
		panicE(_db.AutoMigrate(&models.Wallet{}))
		panicE(_db.AutoMigrate(&models.Bomb{}))
		panicE(_db.AutoMigrate(&models.BombGrab{}))
		panicE(_db.AutoMigrate(&models.Version{}))
		panicE(_db.AutoMigrate(&models.Activity{}))
		panicE(_db.AutoMigrate(&models.ItemsHistory{}))
		panicE(_db.AutoMigrate(&models.BombActivity{}))
	}
}

func panicE(errs ...error) {
	for _, err := range errs {
		if err != nil {
			panic(err)
		}
	}
}
