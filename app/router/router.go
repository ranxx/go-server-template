package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/router/activity"
	"github.com/ranxx/go-server-template/app/router/bomb"
	"github.com/ranxx/go-server-template/app/router/common"
	"github.com/ranxx/go-server-template/app/router/device"
	"github.com/ranxx/go-server-template/app/router/game"
	"github.com/ranxx/go-server-template/app/router/storage"
	"github.com/ranxx/go-server-template/app/router/user"
	"github.com/ranxx/go-server-template/app/router/wallet"
	"github.com/ranxx/go-server-template/app/router/ws"
	"github.com/ranxx/go-server-template/internal/middleware"
)

// Router router
func Router(e *gin.RouterGroup) {
	apiV1(e)
	gameWsDocs(e)
}

func apiV1(r *gin.RouterGroup) {
	r.Use(middleware.GinVersion())
	{
		user := user.NewUser()
		r.POST("/users/login", middleware.EncodeGinResponse(user.Login).GinWithDBTx)                                // 登录
		r.GET("/users/profile", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.Profile).Gin)            // 获取用户信息
		r.POST("/users/name", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.Name).GinWithDBTx)         // 设置用户名
		r.POST("/users/name/exist", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.Exist).Gin)          // 用户名是否存在
		r.POST("/users/nickname", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.NickName).GinWithDBTx) // 设置昵称
		r.POST("/users/avatar", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.Avatar).GinWithDBTx)     // 设置头像
		r.POST("/users/invite", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.Invite).GinWithDBTx)     // 绑定邀请关系
		r.GET("/users/search", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.Search).Gin)              // 搜索用户
		r.DELETE("/users", middleware.JwtGinAuth(), middleware.EncodeGinResponse(user.Delete).GinWithDBTx)          // 删除用户
	}

	{
		storage := storage.NewStorage()
		r.POST("/storage/upload", middleware.JwtGinAuth(), middleware.EncodeGinResponse(storage.Upload).Gin) // 上传文件
		middleware.SkipBody("/storage/upload", http.MethodPost)
	}

	{
		device := device.NewDevice()
		r.POST("/device/register", middleware.JwtGinAuth(), middleware.EncodeGinResponse(device.Register).GinWithDBTx) // 设备注册
		r.POST("/device/push", middleware.JwtGinAuth(), middleware.EncodeGinResponse(device.PushNotification).Gin)     // 推送锁屏通知
		r.POST("/device/live", middleware.JwtGinAuth(), middleware.EncodeGinResponse(device.PushLiveActivities).Gin)   // 实时活动推送
	}

	{
		game := game.NewGame()
		r.GET("/game/history", middleware.JwtGinAuth(), middleware.EncodeGinResponse(game.History).Gin) // 游戏记录
	}

	{
		bombbunny := game.NewBombBunny()
		r.POST("/game/bombbunny/start", middleware.JwtGinAuth(), middleware.EncodeGinResponse(bombbunny.Start).GinWithDBTx)   // 开始炸弹兔游戏
		r.GET("/game/bombbunny/config", middleware.JwtGinAuth(), middleware.EncodeGinResponse(bombbunny.Config).Gin)          // 获取炸弹兔配置
		r.POST("/game/bombbunny/result", middleware.JwtGinAuth(), middleware.EncodeGinResponse(bombbunny.Result).GinWithDBTx) // 提交炸弹兔结果
	}

	{
		coin := game.NewCoin()
		r.POST("/game/coin/flip", middleware.JwtGinAuth(), middleware.EncodeGinResponse(coin.Flip).GinWithDBTx) // 猜硬币
		r.GET("/game/coin/summery", middleware.JwtGinAuth(), middleware.EncodeGinResponse(coin.Summery).Gin)    // 游戏统计
	}

	{
		wallet := wallet.NewWallet()
		r.POST("/wallets", middleware.JwtGinAuth(), middleware.EncodeGinResponse(wallet.Create).GinWithDBTx) // 钱包创建
		r.GET("/wallets", middleware.JwtGinAuth(), middleware.EncodeGinResponse(wallet.List).Gin)            // 钱包列表
	}

	{
		activity := activity.NewActivity()
		r.GET("/activities", middleware.JwtGinAuth(), middleware.EncodeGinResponse(activity.List).Gin) // 活动列表
	}

	{
		common := common.NewCommon()
		r.GET("/common/avatar", middleware.EncodeGinResponse(common.Avatar).Gin) // 头像列表
	}

	{
		bomb := bomb.NewBomb()
		r.POST("/bombs", middleware.JwtGinAuth(), middleware.EncodeGinResponse(bomb.Create).GinWithDBTx)    // 创建炸弹
		r.POST("/bombs/grab", middleware.JwtGinAuth(), middleware.EncodeGinResponse(bomb.Grab).GinWithDBTx) // 抢炸弹
		r.GET("/bombs", middleware.JwtGinAuth(), middleware.EncodeGinResponse(bomb.Get).Gin)                // 获取炸弹信息
		r.GET("/bombs/result", middleware.JwtGinAuth(), middleware.EncodeGinResponse(bomb.Result).Gin)      // 获取炸弹结果
	}
}

// GameRouter router
func GameRouter(r *gin.RouterGroup) {
	{
		ws := ws.NewWs()
		r.GET("/game/ws", middleware.JwtGinAuth(), ws.GameHandle)
	}
}

func gameWsDocs(r *gin.RouterGroup) {
	ws := ws.NewWs()
	r.GET("/game/docs", ws.GameDocs)                                           // 游戏消息文档
	r.GET("/game/messages", middleware.EncodeGinResponse(ws.GameMessages).Gin) // 游戏消息API
}
