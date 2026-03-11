package router

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	adminRouter "github.com/ranxx/go-server-template/admin/router"
	appRouter "github.com/ranxx/go-server-template/app/router"
	"github.com/ranxx/go-server-template/app/router/bomb"
	"github.com/ranxx/go-server-template/config"

	adminDocs "github.com/ranxx/go-server-template/docs/admin" // 导入后台文档
	userDocs "github.com/ranxx/go-server-template/docs/user"   // 导入用户文档
	"github.com/ranxx/go-server-template/internal/middleware"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Router router
func Router() *gin.Engine {
	e := gin.New()
	appRouter.GameRouter(e.Group("/api/v1"))

	e.Use(middleware.GinCors())
	e.Use(gin.Logger())
	e.Use(middleware.GinLogger())
	e.Use(middleware.GinRecover())

	userDocs.SwaggerInfouser.Host = config.GetConfig().Docs.Host
	adminDocs.SwaggerInfoadmin.Host = config.GetConfig().Docs.Host
	e.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler, ginSwagger.InstanceName("user")))
	e.GET("/swagger-admin/*any", ginSwagger.WrapHandler(swaggerfiles.Handler, ginSwagger.InstanceName("admin")))

	e.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/49csstatic/") {
			c.Header("Cache-Control", "public, max-age=31536000")
		}
		c.Next()
	})
	e.StaticFS("/49csstatic", gin.Dir(config.GetConfig().Static.Dir, false))
	middleware.SkipBody("/49csstatic", http.MethodGet)

	e.GET("/.well-known/apple-app-site-association", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.File(".well-known/apple-app-site-association")
	})

	e.GET("/bomb/:id", bomb.Share)

	appRouter.Router(e.Group("/api/v1"))
	adminRouter.Router(e.Group("/admin/api/v1"))
	return e
}
