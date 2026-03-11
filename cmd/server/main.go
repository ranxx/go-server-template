package main

import (
	"flag"
	"fmt"
	"net/http"

	initd "github.com/ranxx/go-server-template/app/init"
	"github.com/ranxx/go-server-template/config"
	_ "github.com/ranxx/go-server-template/game"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/migrate"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/router"
)

var (
	configPath = flag.String("config", "./config/config.yaml", "config file path")
)

func init() {
	flag.Parse()
}

// Init init
func Init() {
	config.Init(*configPath)
	log.Init()
	db.InitMysql(config.GetConfig().Mysql)
	db.SetMysqlDebug(true)
	migrate.Init(db.GetDefault())
	db.InitRedis(config.GetConfig().Redis)
	initd.Init()
}

func main() {
	defer func() {
		initd.Close()
	}()
	Init()
	fmt.Println("Launch address:", config.GetConfig().Addr)
	fmt.Println(http.ListenAndServe(config.GetConfig().Addr, router.Router()))
}
