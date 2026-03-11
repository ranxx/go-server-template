package login

import (
	"time"

	"github.com/ranxx/go-server-template/game/core"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/network"
	"github.com/ranxx/go-server-template/internal/router"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Login 登录逻辑
type Login struct {
}

func init() {
	core.Register(NewLogin())
}

// NewLogin new login
func NewLogin() *Login {
	return &Login{}
}

// InitRouter 初始化路由
func (l *Login) InitRouter(router router.Register) {
	router.Register(&types.GameLoginRequest{}, l.Login)
	router.Register(&types.GameHeartbeatRequest{}, l.Heartbeat)
}

// Login 登录处理
func (l *Login) Login(ctx *core.Context, conn network.Connection, req *types.GameLoginRequest) error {
	ctx2, err := middleware.JwtAuth2(req.Token)
	if err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	userID, err := middleware.GetUserIDFromCtx(ctx2)
	if err != nil {
		log.Logrus().Errorln(err)
		return err
	}
	conn.SetMetadata(constants.MetadataUserIDKey, userID)
	conn.SetID(userID)

	user, ok, err := core.Get().GetUserCacher().ShouldGet(userID)
	if err != nil {
		log.Logrus().Errorln("user not found in cache")
		return err
	}
	_ = ok

	user.Connection = conn
	core.Get().GetServer().GetConnectionManager().AuthenticateConnection(conn)
	log.Logrus().Println("user connected:", user.ID, "success")

	user.Send(&types.GameLoginResponse{})
	return nil
}

// Heartbeat 心跳处理
func (l *Login) Heartbeat(ctx *core.Context, user *core.User, req *types.GameHeartbeatRequest) error {
	log.Logrus().Println("heartbeat from user:")
	user.Send(&types.GameHeartbeatResponse{
		Now: time.Now().UnixMilli(),
	})
	return nil
}
