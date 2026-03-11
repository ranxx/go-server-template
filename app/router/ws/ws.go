package ws

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/game/core"
	"github.com/ranxx/go-server-template/game/room"
	"github.com/ranxx/go-server-template/internal/types"
)

// Ws WebSocket 路由处理
type Ws struct {
}

// NewWs 创建新的 Ws 实例
func NewWs() *Ws {
	_ws := &Ws{}
	return _ws
}

// GameHandle 处理游戏 WebSocket 连接
func (w *Ws) GameHandle(ctx *gin.Context) {
	// uid, err := middleware.GetUserIDFromCtx(ctx)
	// if err != nil {
	// 	log.Logrus().Errorln(err)
	// 	return
	// }

	// if err := core.Get().GetServer().HandleWebSocket(ctx.Request, ctx.Writer, uid, map[any]any{constants.MetadataUserIDKey: uid}); err != nil {
	// 	log.Logrus().Errorln(err)
	// 	return
	// }
}

// ImHandle 处理即时通讯 WebSocket 连接
func (w *Ws) ImHandle(ctx *gin.Context) (any, error) {
	return nil, nil
}

// GameDocs 生成游戏消息文档页面
func (w *Ws) GameDocs(ctx *gin.Context) {
	ctx.Header("Content-Type", "text/html; charset=utf-8")
	ctx.String(200, HTML)
}

func (w *Ws) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	// if r.Method != "GET" {
	// 	http.Error(rw, "Method not allowed", http.StatusMethodNotAllowed)
	// 	return
	// }

	// r, err := middleware.JwtAuth(rw, r)
	// if err != nil {
	// 	http.Error(rw, err.Error(), http.StatusUnauthorized)
	// 	return
	// }
	// uid, err := middleware.GetUserIDFromCtx(r.Context())
	// if err != nil {
	// 	log.Logrus().Errorln(err)
	// 	http.Error(rw, err.Error(), http.StatusUnauthorized)
	// 	return
	// }
	// if err := core.Get().GetServer().HandleWebSocket(r, rw, uid, map[any]any{constants.MetadataUserIDKey: uid}); err != nil {
	// 	log.Logrus().Errorln(err)
	// 	return
	// }
}

// GetRooms 获取所有房间信息
func (w *Ws) GetRooms(ctx *gin.Context) (any, error) {
	rooms := core.Get().GetRoomManager().GetAllRooms()

	ret := []*types.Room{}
	for _, _room := range rooms {
		ret = append(ret, room.ConvertRoom(_room))
	}

	return ret, nil
}
