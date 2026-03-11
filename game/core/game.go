package core

import (
	"context"
	"fmt"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/network"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Game 游戏逻辑处理
type Game struct {
}

// OnConnect 连接建立时的回调
func (g *Game) OnConnect(ctx context.Context, conn network.Connection) error {
	return nil
	// v, ok := conn.GetMetadata(constants.MetadataUserIDKey)
	// if !ok || v == nil {
	// 	log.Logrus().Errorln("missing uid in metadata")
	// 	err := errors.NewErrCode(errors.ErrTokenInvalid, "missing uid in metadata")
	// 	return err
	// }
	// uid, ok := v.(string)
	// if !ok || uid == "" {
	// 	log.Logrus().Errorln("invalid uid in metadata")
	// 	err := errors.NewErrCode(errors.ErrTokenInvalid, "invalid uid in metadata")
	// 	return err
	// }
	// conn.SetID(uid)

	// user, ok, err := Get().GetUserCacher().ShouldGet(uid)
	// if err != nil {
	// 	log.Logrus().Errorln("user not found in cache")
	// 	err := errors.NewErrCode(errors.ErrTokenInvalid, "user not found in cache")
	// 	return err
	// }
	// user.Connection = conn
	// Get().GetServer().GetConnectionManager().AuthenticateConnection(conn)
	// log.Logrus().Println("user connected:", user.ID, "success")
	// return nil
}

// OnMessage 收到消息时的回调
func (g *Game) OnMessage(ctx context.Context, conn network.Connection, data any) error {
	if types.GameDefaultCoder.GetIDByMessage(data) == 1 {
		Get().GetWorker().Go("", func() {
			ctx2 := NewContext(ctx, Get())
			Get().GetRouter().Router(ctx2, conn, data)
		})
		return nil
	}
	v, ok := conn.GetMetadata(constants.MetadataUserIDKey)
	if !ok || v == nil {
		log.Logrus().Errorln("missing uid in metadata")
		err := errors.NewErrCode(errors.ErrTokenInvalid, "missing uid in metadata")
		return err
	}

	user, ok, err := Get().GetUserCacher().ShouldGet(v.(string))
	if !ok || user == nil {
		log.Logrus().Errorln("user not found in cache")
		err := errors.NewErrCode(errors.ErrTokenInvalid, "user not found in cache")
		return err
	}
	user.Connection = conn
	_ = err

	// val, err := types.GameDefaultCoder.Unmarshal(data.([]byte))
	// if err != nil {
	// 	log.Logrus().Errorln("failed to unmarshal message:", err, "uid:", user.ID, "data:", fmt.Sprintf("%s", data), "raw:", data)
	// 	return errors.NewErrCode(errors.ErrBadRequest, "invalid message format")
	// }

	log.Logrus().Println("收到消息 uid:", user.ID, "msgid:", types.GameDefaultCoder.GetIDByMessage(data), "data:", fmt.Sprintf("%#v", data))

	Get().GetWorker().Go(user.ID, func() {
		ctx2 := NewContext(ctx, Get())
		Get().GetRouter().Router(ctx2, user, data)
	})
	return nil
}

// OnDisconnect 连接断开时的回调
func (g *Game) OnDisconnect(ctx context.Context, conn network.Connection, err error) {
	v, ok := conn.GetMetadata(constants.MetadataUserIDKey)
	if !ok || v == nil {
		log.Logrus().Errorln("missing uid in metadata")
		return
	}

	if !Get().GetUserCacher().Exists(v.(string)) {
		log.Logrus().Errorln("user not found in cache")
		return
	}

	user, ok, err := Get().GetUserCacher().ShouldGet(v.(string))
	if !ok || user == nil {
		log.Logrus().Errorln("user not found in cache")
		return
	}

	user.Connection = nil // 移除
	Get().GetRoomManager().LeaveAllRooms(user.GetID())

	Get().userCacher.Del(user.GetID())
	log.Logrus().Println("user disconnected:", user.GetID(), "success")
}

// OnError 发生错误时的回调
func (g *Game) OnError(ctx context.Context, conn network.Connection, err error) {
	log.Logrus().Errorf("WebSocket uid:%s error: %v", conn.GetID(), err)
}
