package init

import (
	"github.com/ranxx/go-server-template/admin/bomb"
	"github.com/ranxx/go-server-template/app/game"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/game/core"
	"github.com/ranxx/go-server-template/internal/bot"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/delay"
	"github.com/ranxx/go-server-template/internal/dlock"
	"github.com/ranxx/go-server-template/internal/key"
	"github.com/ranxx/go-server-template/internal/provider/eth"
	"github.com/ranxx/go-server-template/internal/storage"
	"github.com/ranxx/go-server-template/internal/tasker"
	"github.com/ranxx/go-server-template/internal/version"
)

var (
	_close = make(chan struct{})
)

// Init 初始化模块
func Init() {
	dlock.InitLocker(db.Redis())

	if _, err := eth.InitClient(config.GetConfig().Ethereum); err != nil {
		panic(err)
	}

	core.Init()

	storage.Init(config.GetConfig().S3)

	bot.Init()

	delay.Init(key.InitKeyer(":", "delay"), delay.WithClose(_close)).Start()

	version.Init()

	game.Init()

	bomb.Init()

	tasker.Init()
}

// Close 关闭模块
func Close() {
	tasker.Stop()
	close(_close)
	core.Close()
}
