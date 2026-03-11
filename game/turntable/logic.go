package turntable

import (
	"time"

	"github.com/ranxx/go-server-template/game/core"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/room"
	"github.com/ranxx/go-server-template/internal/router"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Turntable 转盘逻辑
type Turntable struct {
}

func init() {
	core.Register(NewTurntable())
}

// NewTurntable 创建转盘逻辑
func NewTurntable() *Turntable {
	return &Turntable{}
}

// InitRouter 初始化路由
func (t *Turntable) InitRouter(router router.Register) {
	router.Register(&types.GameTurntableCreateRequest{}, t.Create)
	router.Register(&types.GameTurntableStartRequest{}, t.Start)
}

// GetGameType 获取游戏类型
func (t *Turntable) GetGameType() constants.GameType {
	return constants.GameTypeTurnTable
}

// Run 运行转盘逻辑
func (t *Turntable) Run(ctx *core.Context, room room.Roomer) {
	data, ok := room.GetMetadata(room.GetID())
	if !ok || data == nil {
		return
	}
	d := data.(*Data)
	if len(d.Loser) <= 0 {
		return
	}

	// 每隔3s随机安全一个赢家，直到只剩一个人，就是输家
	users := room.GetUsers()
	end := (len(users) - 1) * 3
	endT := d.Start.Add(time.Duration(end) * time.Second)
	if time.Now().Before(endT) {
		return
	}

	log.Logrus().Println("turntable room ended:", room.GetID())

	userIds := make(models.Slice[string], 0, len(users))
	for _, v := range users {
		userIds = append(userIds, v.GetID())
	}

	if err := dao.GetGameHistory().Create(ctx, &models.GameHistory{
		Name:    room.GetName(),
		Type:    t.GetGameType(),
		Status:  constants.GameStatusEnded,
		UserIds: userIds,
		Owner:   room.GetOwner(),
		Settle: &models.GameTurntableV1{
			Winers: d.Winers,
			Loser:  d.Loser,
		},
	}); err != nil {
		log.Logrus().Errorln("failed to create game history:", err)
		return
	}

	// 结束
	room.SetStatus(constants.RoomStatusEnd)
}

// Create 创建转盘抽奖
func (t *Turntable) Create(ctx *core.Context, user *core.User, req *types.GameTurntableCreateRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok || room == nil {
		log.Logrus().Errorln("room not found:", user.RoomID)
		return errors.NewErrCode(errors.ErrRoomNotFound, "room not found")
	}
	ctx.GetWorker().Go(room.GetID(), func() {
		// 已经结算就不管
		if room.GetStatus() == constants.RoomStatusEnd {
			log.Logrus().Errorln("room already ended:", room.GetID())
			user.Send(&types.GameErrorResponse{
				Code:    errors.ErrRoomAlreadyEnded,
				Message: "room already ended",
			})
			return
		}
		if _, ok := room.GetMetadata(room.GetID()); ok {
			return
		}

		room.SetMetadata(room.GetID(), &Data{
			RoomID: room.GetID(),
			Loser:  "",
			Winers: []string{},
			Start:  time.Now(),
		})

		user.Send(&types.GameTurntableCreateResponse{})
		room.Broadcast(&types.GameTurntableCreateNotify{
			RoomID: room.GetID(),
			UserID: user.GetID(),
		}, user.GetID())
	})
	return nil
}

// Start 开始
func (t *Turntable) Start(ctx *core.Context, user *core.User, req *types.GameTurntableStartRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok || room == nil {
		log.Logrus().Errorln("room not found:", user.RoomID)
		return errors.NewErrCode(errors.ErrRoomNotFound, "room not found")
	}
	ctx.GetWorker().Go(room.GetID(), func() {
		// 已经结算就不管
		if room.GetStatus() == constants.RoomStatusEnd {
			log.Logrus().Errorln("room already ended:", room.GetID())
			user.Send(&types.GameErrorResponse{
				Code:    errors.ErrRoomAlreadyEnded,
				Message: "room already ended",
			})
			return
		}
		// TODO: 人数不够不能玩

		data, ok := room.GetMetadata(room.GetID())
		if !ok || data == nil {
			log.Logrus().Errorln("turntable not found in room metadata:", room.GetID())
			user.Send(&types.GameErrorResponse{
				Code:    errors.ErrBadRequest,
				Message: "turntable not found",
			})
			return
		}
		d := data.(*Data)
		if len(d.Loser) > 0 {
			return
		}
		user.Send(&types.GameTurntableStartResponse{
			RoomID: room.GetID(),
		})
		room.Broadcast(&types.GameTurntableStartNotify{
			RoomID: room.GetID(),
			UserID: user.GetID(),
		}, user.GetID())

		go func() {
			time.Sleep(1 * time.Second)
			go t.Settle(ctx, user) // 自动结算
		}()
	})
	return nil
}

// Settle 结算
func (t *Turntable) Settle(ctx *core.Context, user *core.User) error {
	// 随机一个输家
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok || room == nil {
		log.Logrus().Errorln("room not found:", user.RoomID)
		return errors.NewErrCode(errors.ErrRoomNotFound, "room not found")
	}

	ctx.GetWorker().Go(room.GetID(), func() {
		// 已经结算就不管
		if room.GetStatus() == constants.RoomStatusEnd {
			log.Logrus().Errorln("room already ended:", room.GetID())
			user.Send(&types.GameErrorResponse{
				Code:    errors.ErrRoomAlreadyEnded,
				Message: "room already ended",
			})
			return
		}
		data, ok := room.GetMetadata(room.GetID())
		if !ok || data == nil {
			log.Logrus().Errorln("turntable not found in room metadata:", room.GetID())
			user.Send(&types.GameErrorResponse{
				Code:    errors.ErrBadRequest,
				Message: "turntable not found",
			})
			return
		}
		d := data.(*Data)
		if len(d.Loser) > 0 {
			return
		}

		d.Loser, d.Winers = t.DrawLoserAndWiners(room.GetUsers())
		room.Broadcast(&types.GameTurntableSettleNotify{
			RoomID: room.GetID(),
			Loser:  d.Loser,
			Winers: d.Winers,
		})
	})
	return nil
}

// DrawLoserAndWiners 抽取输家和赢家
func (t *Turntable) DrawLoserAndWiners(users map[string]room.User) (string, []string) {
	var userIDs []string
	for uid := range users {
		userIDs = append(userIDs, uid)
	}
	if len(userIDs) == 0 {
		return "", nil
	}
	loserIndex := time.Now().UnixNano() % int64(len(userIDs))
	loser := userIDs[loserIndex]

	var winers []string
	for _, uid := range userIDs {
		if uid != loser {
			winers = append(winers, uid)
		}
	}
	return loser, winers
}
