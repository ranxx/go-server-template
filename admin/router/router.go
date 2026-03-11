package router

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/internal/middleware"

	adminActivity "github.com/ranxx/go-server-template/admin/router/activity"
	adminBomb "github.com/ranxx/go-server-template/admin/router/bomb"
	adminGame "github.com/ranxx/go-server-template/admin/router/game"
	adminInvite "github.com/ranxx/go-server-template/admin/router/invite"
	adminSetting "github.com/ranxx/go-server-template/admin/router/setting"
	adminUser "github.com/ranxx/go-server-template/admin/router/user"
	adminVersion "github.com/ranxx/go-server-template/admin/router/version"
	adminWallet "github.com/ranxx/go-server-template/admin/router/wallet"
)

// Router admin router
func Router(r *gin.RouterGroup) {
	{
		user := adminUser.NewUser()
		r.POST("/users/login", middleware.EncodeGinResponse(user.Login).GinWithDBTx)                         // 登录
		r.GET("/users", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(user.List).Gin)           // 用户列表
		r.PUT("/users", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(user.Update).GinWithDBTx) // 更新用户
		r.DELETE("/users", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(user.Delete).Gin)      // 删除用户
	}

	{
		bomb := adminBomb.NewBomb()
		r.GET("/bombs", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.List).Gin)                // 炸弹列表
		r.DELETE("/bombs", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.Delete).Gin)           // 删除炸弹
		r.GET("/bombs/grabs", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.GrabList).Gin)      // 抢炸弹列表
		r.DELETE("/bombs/grabs", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.GrabDelete).Gin) // 删除抢炸弹记录

		r.GET("/bombs/activities", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.ActivityList).Gin)       // 炸弹活动列表
		r.POST("/bombs/activities", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.ActivityCreate).Gin)    // 创建炸弹活动
		r.PUT("/bombs/activities/:id", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.ActivityUpdate).Gin) // 更新炸弹活动
		r.DELETE("/bombs/activities", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(bomb.ActivityDelete).Gin)  // 删除炸弹活动
	}

	{
		game := adminGame.NewGame()
		r.GET("/games/history", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(game.HistoryList).Gin)      // 游戏历史列表
		r.DELETE("/games/history", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(game.HistoryDelete).Gin) // 删除游戏历史
	}

	{
		activity := adminActivity.NewActivity()
		r.GET("/activities", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(activity.List).Gin)      // 活动列表
		r.DELETE("/activities", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(activity.Delete).Gin) // 删除活动
	}

	{
		invite := adminInvite.NewInvite()
		r.GET("/invites", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(invite.List).Gin)      // 邀请列表
		r.PUT("/invites", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(invite.Update).Gin)    // 更新邀请
		r.DELETE("/invites", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(invite.Delete).Gin) // 删除邀请
	}

	{
		version := adminVersion.NewVersion()
		r.POST("/versions", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(version.Create).Gin)   // 创建版本
		r.GET("/versions", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(version.List).Gin)      // 版本列表
		r.PUT("/versions", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(version.Update).Gin)    // 更新版本
		r.DELETE("/versions", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(version.Delete).Gin) // 删除版本
	}

	{
		wallet := adminWallet.NewWallet()
		r.GET("/wallets", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(wallet.List).Gin)             // 钱包列表
		r.DELETE("/wallets", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(wallet.Delete).Gin)        // 删除钱包
		r.POST("/wallets/airdrop", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(wallet.Airdrop).Gin) // 钱包空投
	}

	{
		s := adminSetting.NewSetting()
		r.GET("/settings", middleware.AdminJwtGinAuth(), middleware.EncodeGinResponse(s.Get).Gin) // 获取设置
	}
}
