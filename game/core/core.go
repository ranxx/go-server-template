package core

import (
	"context"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/functional"
	"github.com/ranxx/go-server-template/internal/message"
	"github.com/ranxx/go-server-template/internal/network"
	"github.com/ranxx/go-server-template/internal/network/tcp"
	"github.com/ranxx/go-server-template/internal/pack"
	"github.com/ranxx/go-server-template/internal/room"
	"github.com/ranxx/go-server-template/internal/router"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/work"
)

var (
	_core         *Core
	_close        = make(chan struct{})
	_func         *functional.Function
	_models       = make([]any, 0, 10)
	_gameLogicRun = map[constants.GameType]LogicRuner{}
)

// LogicRuner 房间运行逻辑接口
type LogicRuner interface {
	GetGameType() constants.GameType
	Run(ctx *Context, room room.Roomer)
}

// Core core
type Core struct {
	// server        ws.WebSocketServer
	server        network.Server
	userCacher    UserCacher
	roomManager   room.Manager
	worker        work.AnyHashWorker
	inviteManager *InviteManager
	router        router.Router
	coder         message.Msger
}

// GetServer 获取 WebSocket 服务器
func (c *Core) GetServer() network.Server {
	return c.server
}

// GetUserCacher 获取用户缓存器
func (c *Core) GetUserCacher() UserCacher {
	return c.userCacher
}

// GetRoomManager 获取房间管理器
func (c *Core) GetRoomManager() room.Manager {
	return c.roomManager
}

// GetWorker 获取工作池
func (c *Core) GetWorker() work.AnyHashWorker {
	return c.worker
}

// GetInviteManager 获取邀请管理器
func (c *Core) GetInviteManager() *InviteManager {
	return c.inviteManager
}

// GetRouter 获取路由器
func (c *Core) GetRouter() router.Router {
	return c.router
}

// GetCoder get coder
func (c *Core) GetCoder() message.Msger {
	return c.coder
}

// GetLogicRuner 获取游戏逻辑运行器
func (c *Core) GetLogicRuner(gameType constants.GameType) LogicRuner {
	r, _ := _gameLogicRun[gameType]
	return r
}

// Register register model
func Register(models ...any) {
	_models = append(_models, models...)
}

// Get get core
func Get() *Core {
	return _core
}

// WithContext 获取带有 core 的上下文
func WithContext(ctx context.Context) *Context {
	return NewContext(ctx, _core)
}

// Init 初始化游戏服务器
func Init() {
	_core = &Core{
		server: tcp.NewServer(
			network.WithAddress(config.GetConfig().Game.Address),
			network.WithCoder(types.GameDefaultCoder),
			network.WithMaxConnections(10000),
			network.WithMessageHandler(&Game{}),
			network.WithPacker(pack.Default()),
		),
		userCacher:    NewUserCacher(),
		roomManager:   room.NewDefaultRoomManager(10000, false),
		worker:        work.NewAnyHashWork(10000, 1000, _close),
		inviteManager: NewInviteManager(),
		router:        router.NewRouter(),
		coder:         types.GameDefaultCoder,
	}

	_func = functional.NewFunction(Get().GetRouter())
	_func.Init(_models[:]...)
	_func.Start()

	registerGameLogicRun()

	Get().server.Start(context.Background())
	Get().GetWorker().Start()
}

// Close 关闭游戏服务器
func Close() {
	close(_close)
	Get().GetWorker().Wait()
}

func registerGameLogicRun() {
	for _, v := range _models {
		r, ok := v.(LogicRuner)
		if !ok {
			continue
		}
		_gameLogicRun[r.GetGameType()] = r
	}
}
