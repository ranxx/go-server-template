package main

import (
	"fmt"
	"net/http"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/router"
)

// @title jellyfish doc
// @version 1.0
// @description 这是jellyfish-core文档，用户端的 BasePath `/api/v1`
// @contact.name axing
// @host localhost:12350
// @BasePath /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @#description 怎么获取 Authorization
func main() {
	fmt.Println("Launch address:", config.GetConfig().Addr)
	fmt.Println(http.ListenAndServe(config.GetConfig().Addr, router.Router()))
}
