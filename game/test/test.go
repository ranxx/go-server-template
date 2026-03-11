package test

import (
	"github.com/ranxx/go-server-template/game/core"
	"github.com/ranxx/go-server-template/internal/router"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Test 测试逻辑
type Test struct {
}

func init() {
	core.Register(NewTest())
}

// NewTest 创建测试逻辑
func NewTest() *Test {
	return &Test{}
}

// InitRouter 初始化路由
func (t *Test) InitRouter(router router.Register) {
	router.Register(&types.GameTestEchoRequest{}, t.Echo)
}

// Echo 测试 Echo 请求
func (t *Test) Echo(ctx *core.Context, user *core.User, req *types.GameTestEchoRequest) error {
	if err := user.Send(&types.GameTestEchoResponse{Echo: req.Echo}); err != nil {
		log.Logrus().Errorln(err)
		return nil
	}
	log.Logrus().Println("Echo 消息已发送:", user.ID, "data:", req.Echo)
	return nil
}
