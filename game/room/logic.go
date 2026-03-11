package room

import (
	"context"
	"time"

	"github.com/ranxx/go-server-template/game/core"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/room"
	"github.com/ranxx/go-server-template/internal/router"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// Room 房间处理
type Room struct {
}

// NewRoom new room
func NewRoom() *Room {
	return &Room{}
}

func init() {
	core.Register(NewRoom())
}

// InitRouter 初始化路由
func (r *Room) InitRouter(router router.Register) {
	router.Register(&types.GameRoomCreateRequest{}, r.Create)
	router.Register(&types.GameRoomJoinRequest{}, r.Join)
	router.Register(&types.GameRoomLeaveRequest{}, r.Leave)
	router.Register(&types.GameRoomDismissRequest{}, r.Dismiss)
	router.Register(&types.GameRoomStartSelectGameRequest{}, r.StartGameSelect)
	router.Register(&types.GameRoomSelectGameRequest{}, r.GameSelect)
	router.Register(&types.GameRoomModifyRequest{}, r.Modify)
	router.Register(&types.GameRoomListRequest{}, r.List)
}

// Run 房间运行逻辑
func (r *Room) Run(room room.Roomer) {
	ctx := core.WithContext(context.Background())
	ctx.GetWorker().Go(room.GetID(), func() {
		// 已经结算就不管
		if room.GetStatus() == constants.RoomStatusEnd {
			return
		}
		handler := ctx.GetLogicRuner(room.GetType())
		if handler == nil {
			log.Logrus().Debugf("房间 %s 没有对应的游戏逻辑处理器，游戏类型: %d", room.GetID(), room.GetType())
			return
		}
		handler.Run(ctx, room)
	})
}

// ConvertRoom 转换房间信息为可传输格式
func ConvertRoom(room room.Roomer) *types.Room {
	users := room.RangeUsers()
	watchs := room.RangeWatchs()

	_users := make([]*models.UserSimple, 0, len(users))
	_watchs := make([]*models.UserSimple, 0, len(watchs))
	for _, v := range users {
		_users = append(_users, v.(*core.User).ConvertSimple())
	}
	for _, v := range watchs {
		_watchs = append(_watchs, v.(*core.User).ConvertSimple())
	}

	return &types.Room{
		ID:     room.GetID(),
		Name:   room.GetName(),
		Status: room.GetStatus(),
		Type:   room.GetType(),
		Owner:  room.GetOwner(),
		Users:  _users,
		Watchs: _watchs,
	}
}

// InternalCreate 内部创建房间
func (r *Room) InternalCreate(ctx *core.Context, base *room.Base, users ...*core.User) (*room.DefaultRoom, error) {
	room := room.NewDefaultRoom(base)
	if err := ctx.GetRoomManager().AddRoom(room); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	log.Logrus().Infoln("room created:", room)

	room.RegisterRun(r)

	ctx.GetRoomManager().StartRoomRun(room)

	return room, nil
}

// Create 创建房间
func (r *Room) Create(ctx *core.Context, user *core.User, req *types.GameRoomCreateRequest) error {
	id := utils.Hash(user.GetID() + time.Now().String())
	ctx.GetWorker().Go(id, func() {
		room := room.NewDefaultRoom(&room.Base{
			ID:        id,
			Name:      req.Name,
			Status:    constants.RoomStatusDefault,
			CreatedAt: time.Now(),
			Users:     make(map[string]room.User),
			Watchers:  make(map[string]room.User),
			Owner:     user.GetID(),
			Metadata:  make(map[any]any),
		})
		if err := ctx.GetRoomManager().AddRoom(room); err != nil {
			log.Logrus().Errorln(err)
			user.Error(err)
			return
		}

		log.Logrus().Infoln("room created:", room)

		// 加入房间
		if err := ctx.GetRoomManager().JoinRoom(room.GetID(), user, false); err != nil {
			log.Logrus().Errorln(err)
			user.Error(err)
			return
		}

		user.Send(&types.GameRoomCreateResponse{Room: *ConvertRoom(room)})
		user.Send(&types.GameRoomJoinNotify{ID: room.GetID(), Users: []*models.UserSimple{user.ConvertSimple()}})

		room.RegisterRun(r)

		ctx.GetRoomManager().StartRoomRun(room)

		user.RoomID = room.GetID()
	})
	return nil
}

// Join 加入房间
func (r *Room) Join(ctx *core.Context, user *core.User, req *types.GameRoomJoinRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(req.ID)
	if !ok {
		err := errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
		log.Logrus().WithField("req", req).Errorln(err)
		return err
	}

	ctx.GetWorker().Go(room.GetID(), func() {
		if room.GetStatus() > constants.RoomStatusDefault {
			err := errors.NewErrCode(errors.ErrRoomInGame, "房间状态不可加入")
			log.Logrus().WithField("req", req).Errorln(err)
			user.Error(err)
			return
		}

		if err := ctx.GetRoomManager().JoinRoom(req.ID, user, false); err != nil {
			log.Logrus().WithField("req", req).Errorln(err)
			user.Error(err)
			return
		}

		user.Send(&types.GameRoomJoinResponse{
			Room: *ConvertRoom(room),
		})
		room.Broadcast(&types.GameRoomJoinNotify{ID: room.GetID(), Users: []*models.UserSimple{user.ConvertSimple()}}, user.GetID())

		user.RoomID = room.GetID()
	})
	return nil
}

// Leave 离开房间
func (r *Room) Leave(ctx *core.Context, user *core.User, req *types.GameRoomLeaveRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok {
		err := errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
		log.Logrus().Errorln(err)
		return err
	}
	ctx.GetWorker().Go(room.GetID(), func() {
		if room.GetStatus() > constants.RoomStatusDefault {
			err := errors.NewErrCode(errors.ErrRoomInGame, "房间状态不可离开")
			log.Logrus().WithField("req", req).Errorln(err)
			user.Error(err)
			return
		}

		if err := ctx.GetRoomManager().LeaveRoom(room.GetID(), user.GetID()); err != nil {
			log.Logrus().Errorln(err)
			user.Error(err)
			return
		}

		user.Send(&types.GameRoomLeaveResponse{})
		room.Broadcast(&types.GameRoomLeaveNotify{ID: room.GetID(), UserID: user.GetID()}, user.GetID())
	})
	return nil
}

// Dismiss 解散房间
func (r *Room) Dismiss(ctx *core.Context, user *core.User, req *types.GameRoomDismissRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok {
		err := errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
		log.Logrus().Errorln(err)
		return err
	}

	all := room.RangeAll()

	if err := ctx.GetRoomManager().DeleteRoom(user.RoomID); err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	user.Send(&types.GameRoomDismissResponse{})

	for _, v := range all {
		v.Send(&types.GameRoomDismissNotify{ID: room.GetID()})
	}
	return nil
}

// StartGameSelect 选择游戏开始
func (r *Room) StartGameSelect(ctx *core.Context, user *core.User, req *types.GameRoomStartSelectGameRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok {
		err := errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
		log.Logrus().WithField("req", req).Errorln(err)
		return err
	}
	ctx.GetWorker().Go(room.GetID(), func() {
		room.SetStatus(constants.RoomStatusSelect)
		user.Send(&types.GameRoomStartSelectGameResponse{ID: room.GetID()})
		room.Broadcast(&types.GameRoomStartSelectGameNotify{
			ID:     room.GetID(),
			UserID: user.GetID(),
		}, user.GetID())
	})
	return nil
}

// GameSelect 选择游戏
func (r *Room) GameSelect(ctx *core.Context, user *core.User, req *types.GameRoomSelectGameRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok {
		err := errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
		log.Logrus().WithField("req", req).Errorln(err)
		return err
	}
	ctx.GetWorker().Go(room.GetID(), func() {
		log.Logrus().Infof("房间 %s 选择游戏类型: %d", room.GetID(), req.Type)
		room.SetType(req.Type)
		for k, v := range req.Data {
			room.SetMetadata(k, v)
		}
		user.Send(&types.GameRoomSelectGameResponse{})
		room.Broadcast(&types.GameRoomSelectGameNotify{
			ID:     room.GetID(),
			UserID: user.GetID(),
			Type:   req.Type,
			Data:   req.Data,
		}, user.GetID())
	})
	return nil
}

// Modify 修改房间信息
func (r *Room) Modify(ctx *core.Context, user *core.User, req *types.GameRoomModifyRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok {
		err := errors.NewErrCode(errors.ErrRoomNotFound, "房间不存在")
		log.Logrus().Errorln(err)
		return err
	}
	ctx.GetWorker().Go(room.GetID(), func() {
		room.SetName(req.Name)
		for k, v := range req.Data {
			room.SetMetadata(k, v)
		}
		user.Send(&types.GameRoomModifyResponse{})
		room.Broadcast(&types.GameRoomModifyNotify{
			ID:     room.GetID(),
			UserID: user.GetID(),
			Name:   req.Name,
			Data:   req.Data,
		}, user.GetID())
	})
	return nil
}

// List 获取房间列表
func (r *Room) List(ctx *core.Context, user *core.User, req *types.GameRoomListRequest) error {
	rooms := ctx.GetRoomManager().GetAllRooms()

	resp := &types.GameRoomListResponse{}
	for _, room := range rooms {
		resp.Rooms = append(resp.Rooms, ConvertRoom(room))
	}
	user.Send(resp)
	return nil
}
