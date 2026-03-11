package timberman

import (
	"context"
	"sort"
	"time"

	"github.com/ranxx/go-server-template/game/core"
	gameRoom "github.com/ranxx/go-server-template/game/room"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/room"
	"github.com/ranxx/go-server-template/internal/router"
	"github.com/ranxx/go-server-template/internal/types"
	icontext "github.com/ranxx/go-server-template/pkg/context"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

const matchRoomID = "timberman-match-room"
const treeMaxSize = 120
const maxScoreToWin = 100
const maxMatchDuration = 32 // 最大匹配持续时间，单位秒
const prepareDuration = 2   // 准备时间，单位秒
const matchTimeout = 1      // 匹配超时时间，单位秒，超时后匹配机器人

// Timberman 转盘逻辑
type Timberman struct {
}

func init() {
	core.Register(NewTimberman())
}

// NewTimberman 创建转盘逻辑
func NewTimberman() *Timberman {
	return &Timberman{}
}

// InitRouter 初始化路由
func (t *Timberman) InitRouter(router router.Register) {
	router.Register(&types.GameTimbermanMatchRequest{}, t.Match)
	router.Register(&types.GameTimbermanMatchCancelRequest{}, t.Cancel)
	router.Register(&types.GameTimbermanCreateRequest{}, t.Create)
	router.Register(&types.GameTimbermanActionRequest{}, t.Action)
}

// GetGameType 获取游戏类型
func (t *Timberman) GetGameType() constants.GameType {
	return constants.GameTypeTimberman
}

// Run 运行（计算匹配，检查结束）
func (t *Timberman) Run(ctx *core.Context, room room.Roomer) {
	if room.GetID() == matchRoomID {
		t.MatchRunRobot(ctx, room)
		return
	}
	_data, ok := room.GetMetadata(room.GetID())
	if !ok || _data == nil {
		log.Logrus().Debugf("房间 %s 没有游戏元数据", room.GetID())
		return
	}

	log.Logrus().Debugf("Timberman Run: roomID=%s, IsStart=%v", room.GetID(), _data.(*Data).IsStart)

	// 通知开始
	t.startCheck(ctx, room)

	t.winCheck(ctx, room)
}

// MatchRun 匹配运行
func (t *Timberman) MatchRun(ctx *core.Context, matchRoom room.Roomer) {
	// 把 room users 全部按 1v1 匹配到新房间,并通知房间内的用户匹配成功
	users := matchRoom.GetUsers()

	// 将用户列表转换为切片，超时用户放在前面
	var userList []*core.User
	var normalUsers []*core.User
	hasTimeout := false

	now := time.Now()

	for _, u := range users {
		user, ok := u.(*core.User)
		if !ok {
			continue
		}
		if user.RoomID != matchRoomID {
			matchRoom.RemoveUser(user.GetID())
			continue
		}

		// 检查用户匹配时间
		if matchData, ok := matchRoom.GetMetadata(user.GetID()); ok {
			if md, ok := matchData.(*MatchUserData); ok {
				// 检查是否超时
				if now.Sub(md.JoinTime).Seconds() >= matchTimeout {
					userList = append(userList, user) // 超时用户放前面
					hasTimeout = true
					continue
				}
			}
		}
		normalUsers = append(normalUsers, user)
	}

	// 超时用户在前，正常用户在后
	userList = append(userList, normalUsers...)

	// 依次进行1v1配对
	for i := 0; i+1 < len(userList); i += 2 {
		user1 := userList[i]
		user2 := userList[i+1]

		t.createMatchedRoom(ctx, matchRoom, user1, user2)
	}

	// 如果有剩余的单个玩家且是超时玩家，匹配机器人
	if len(userList)%2 == 1 && hasTimeout {
		lastUser := userList[len(userList)-1]

		// 检查最后一个玩家是否超时
		if matchData, ok := matchRoom.GetMetadata(lastUser.GetID()); ok {
			if md, ok := matchData.(*MatchUserData); ok {
				if now.Sub(md.JoinTime).Seconds() >= matchTimeout {
					bot := NewBot("hard")
					t.createMatchedRoomWithBot(ctx, matchRoom, lastUser, bot)
					log.Logrus().Infof("用户 %s 匹配超时且无其他玩家，已匹配机器人 %s", lastUser.Name, bot.GetUser().Name)
				}
			}
		}
	}
}

// MatchRunRobot 匹配运行
func (t *Timberman) MatchRunRobot(ctx *core.Context, matchRoom room.Roomer) {
	// 把 room users 全部按 1v1 匹配到新房间,并通知房间内的用户匹配成功
	users := matchRoom.GetUsers()

	// 将用户列表转换为切片，超时用户放在前面
	var userList []*core.User

	now := time.Now()

	for _, u := range users {
		user, ok := u.(*core.User)
		if !ok {
			continue
		}
		if user.RoomID != matchRoomID {
			matchRoom.RemoveUser(user.GetID())
			continue
		}

		// 检查用户匹配时间
		if matchData, ok := matchRoom.GetMetadata(user.GetID()); ok {
			if md, ok := matchData.(*MatchUserData); ok {
				// 检查是否超时
				if now.Sub(md.JoinTime).Seconds() >= matchTimeout {
					userList = append(userList, user) // 超时用户放前面
					continue
				}
			}
		}
	}

	// 依次进行1v1配对
	for i := 0; i < len(userList); i++ {
		// 检查最后一个玩家是否超时
		user := userList[i]
		if matchData, ok := matchRoom.GetMetadata(user.GetID()); ok {
			if md, ok := matchData.(*MatchUserData); ok {
				if now.Sub(md.JoinTime).Seconds() >= matchTimeout {
					bot := NewBot("hard")
					t.createMatchedRoomWithBot(ctx, matchRoom, user, bot)
					log.Logrus().Infof("用户 %s 匹配超时且无其他玩家，已匹配机器人 %s", user.Name, bot.GetUser().Name)
				}
			}
		}
	}
}

// Match 匹配
func (t *Timberman) Match(ctx *core.Context, user *core.User, req *types.GameTimbermanMatchRequest) error {
	ctx.GetWorker().Go(matchRoomID, func() {
		_room, ok := ctx.GetRoomManager().GetRoom(matchRoomID)
		if !ok {
			// 创建新的游戏房间
			base := &room.Base{
				ID:        matchRoomID,
				Name:      "Timberman Match Room",
				Status:    constants.RoomStatusPlay,
				Type:      constants.GameTypeTimberman,
				CreatedAt: time.Now(),
				Users:     make(map[string]room.User),
				Watchers:  make(map[string]room.User),
				Metadata:  make(map[any]any),
			}

			newRoom, err := gameRoom.NewRoom().InternalCreate(ctx, base, user)
			if err != nil {
				log.Logrus().Errorln("failed to create matched room with bot:", err)
				return
			}
			_room = newRoom
		}
		_room.AddUser(user)
		user.RoomID = matchRoomID

		// 记录用户加入匹配队列的时间
		_room.SetMetadata(user.GetID(), &MatchUserData{
			JoinTime: time.Now(),
		})

		user.Send(&types.GameTimbermanMatchResponse{})
	})
	return nil
}

// Cancel 取消匹配
func (t *Timberman) Cancel(ctx *core.Context, user *core.User, req *types.GameTimbermanMatchCancelRequest) error {
	ctx.GetWorker().Go(matchRoomID, func() {
		_room, ok := ctx.GetRoomManager().GetRoom(matchRoomID)
		if !ok {
			user.Send(&types.GameTimbermanMatchResponse{})
			return
		}
		_room.RemoveUser(user.GetID())
		// 清理匹配元数据
		_room.SetMetadata(user.GetID(), nil)
		user.RoomID = ""
		user.Send(&types.GameTimbermanMatchResponse{})
	})
	return nil
}

// Create 创建
func (t *Timberman) Create(ctx *core.Context, user *core.User, req *types.GameTimbermanCreateRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok || room == nil {
		log.Logrus().Errorln("room not found:", user.RoomID)
		return errors.NewErrCode(errors.ErrRoomNotFound, "room not found")
	}
	ctx.GetWorker().Go(room.GetID(), func() {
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

		data := &Data{
			RoomID:   room.GetID(),
			Start:    time.Now(),
			Scores:   make(map[string]int64),
			Finish:   make(map[string]int64),
			End:      time.Now().Add(maxMatchDuration * time.Second),
			Tree:     generateTree(treeMaxSize),
			UserSkin: make(map[string]int),
			Rank:     make([]string, 0, 5),
		}

		skins := map[int]bool{}
		for _, v := range room.GetUsers() {
			index := 0
			for {
				index = randUserSkin()
				if _, exists := skins[index]; !exists {
					skins[index] = true
					break
				}
			}
			data.UserSkin[v.GetID()] = index
		}

		room.SetMetadata(room.GetID(), data)

		user.Send(&types.GameTimbermanCreateResponse{
			RoomID:   room.GetID(),
			Tree:     data.Tree,
			End:      data.End.Unix(),
			UserSkin: data.UserSkin,
		})

		room.Broadcast(&types.GameTimbermanCreateNotify{
			RoomID:   room.GetID(),
			UserID:   user.GetID(),
			Tree:     data.Tree,
			End:      data.End.Unix(),
			UserSkin: data.UserSkin,
		})
	})
	return nil
}

// Action 操作
func (t *Timberman) Action(ctx *core.Context, user *core.User, req *types.GameTimbermanActionRequest) error {
	room, ok := ctx.GetRoomManager().GetRoom(user.RoomID)
	if !ok || room == nil {
		log.Logrus().Errorln("room not found:", user.RoomID)
		return errors.NewErrCode(errors.ErrRoomNotFound, "room not found")
	}
	ctx.GetWorker().Go(room.GetID(), func() {
		if room.GetStatus() == constants.RoomStatusEnd {
			log.Logrus().Errorln("room already ended:", room.GetID())
			user.Send(&types.GameErrorResponse{
				Code:    errors.ErrRoomAlreadyEnded,
				Message: "room already ended",
			})
			return
		}

		_data, ok := room.GetMetadata(room.GetID())
		if !ok {
			return
		}
		data := _data.(*Data)

		if !data.IsStart {
			// 游戏未开始，拒绝操作
			log.Logrus().Errorln("game not started:", room.GetID())
			user.Send(&types.GameErrorResponse{
				Code:    errors.ErrGameNotStarted,
				Message: "game not started",
			})
			return
		}

		// 检查当前位置和下一个位置是否有树枝
		currentScore := data.Scores[user.GetID()]
		_ = currentScore
		shouldScore := true

		if req.Action == types.GameTimbermanActionLeft || req.Action == types.GameTimbermanActionRight {
			// 只有在没有撞到树枝的情况下才加分
			if shouldScore {
				data.Scores[user.GetID()]++
				data.Finish[user.GetID()] = int64(time.Since(data.Start.Add(prepareDuration * time.Second)).Milliseconds())
				if data.Finish[user.GetID()] > maxMatchDuration*1000 {
					data.Finish[user.GetID()] = maxMatchDuration * 1000
				}
				if data.Scores[user.GetID()] > maxScoreToWin {
					data.Scores[user.GetID()] = maxScoreToWin
				}
			}
		}

		user.Send(&types.GameTimbermanActionResponse{
			RoomID: room.GetID(),
			Action: req.Action,
			Index:  req.Index,
		})
		room.Broadcast(&types.GameTimbermanActionNotify{
			RoomID:    room.GetID(),
			UserID:    user.GetID(),
			Action:    req.Action,
			UserScore: data.Scores,
			Index:     req.Index,
		}, user.GetID())

		// 是否完成，如果已完成，通知单人结算
		t.selfFinishCheck(ctx, user, room)

		// check win condition
		t.winCheck(ctx, room)
	})
	return nil
}

func (t *Timberman) selfFinishCheck(ctx *core.Context, user *core.User, room room.Roomer) {
	_data, ok := room.GetMetadata(room.GetID())
	if !ok {
		return
	}
	data := _data.(*Data)

	if !data.IsStart {
		return
	}

	if room.GetStatus() == constants.RoomStatusEnd {
		return
	}

	for _, v := range data.Rank {
		if v == user.GetID() {
			return
		}
	}

	if data.Scores[user.GetID()] < maxScoreToWin {
		return
	}

	data.Rank = append(data.Rank, user.GetID())
	room.Broadcast(&types.GameTimbermanSettleOneNotify{
		Rank: int64(len(data.Rank)),
		Ranks: []*types.GameTimbermanRank{
			{User: user.ConvertSimple(), Score: int(data.Scores[user.GetID()]), Finish: data.Finish[user.GetID()]},
		},
		Time: int64(time.Since(data.Start.Add(prepareDuration * time.Second)).Milliseconds()),
	})
}

func (t *Timberman) startCheck(ctx *core.Context, room room.Roomer) {
	_data, ok := room.GetMetadata(room.GetID())
	if !ok {
		return
	}
	data := _data.(*Data)

	if data.IsStart {
		return
	}

	if room.GetStatus() == constants.RoomStatusEnd {
		return
	}

	// 检查是否达到准备时间
	elapsed := time.Since(data.Start).Seconds()
	log.Logrus().Debugf("房间 %s 准备检查: 已过 %.2f 秒, 需要 %d 秒", room.GetID(), elapsed, prepareDuration)
	if elapsed < prepareDuration {
		return
	}

	log.Logrus().Infof("房间 %s 游戏开始！", room.GetID())
	data.IsStart = true
	room.SetStatus(constants.RoomStatusPlay)
	room.Broadcast(&types.GameTimbermanStartNotify{
		RoomID: room.GetID(),
		End:    data.End.Unix(),
	})
}

func (t *Timberman) winCheck(ctx *core.Context, room room.Roomer) {
	// 1. 时间到了（maxMatchDuration 秒）
	// 2. 或者所有玩家都达到 maxScoreToWin 分（所有人都完成）
	_data, ok := room.GetMetadata(room.GetID())
	if !ok {
		return
	}
	data := _data.(*Data)

	if !data.IsStart {
		return
	}

	// 检查是否已经结束
	if room.GetStatus() == constants.RoomStatusEnd {
		return
	}

	users := room.GetUsers()
	if len(users) == 0 {
		return
	}

	// 检查游戏时长
	gameDuration := time.Since(data.Start.Add(time.Second * prepareDuration))
	timeExpired := gameDuration.Seconds() >= maxMatchDuration

	// 检查是否所有玩家都完成了
	allFinished := true
	for uid := range users {
		score := data.Scores[uid]
		if score < maxScoreToWin {
			allFinished = false
			break
		}
		// 记录完成时间（如果还没记录的话）
		if _, exists := data.Finish[uid]; !exists && score >= maxScoreToWin {
			data.Finish[uid] = int64(time.Since(data.Start.Add(prepareDuration * time.Second)).Milliseconds())
		}
	}

	// 条件1: 时间到了
	// 条件2: 所有玩家都完成了
	if timeExpired || allFinished {
		t.settleGame(ctx, room, data, gameDuration)
	}
}

// settleGame 结算游戏
func (t *Timberman) settleGame(ctx *core.Context, room room.Roomer, data *Data, gameDuration time.Duration) (e error) {
	// 设置房间状态为结束
	room.SetStatus(constants.RoomStatusEnd)

	// 如果有机器人，停止它
	if data.Bot != nil {
		data.Bot.Stop()
		log.Logrus().Infof("bot stopped for room: %s", room.GetID())
	}

	// 构建排名列表, 按分数降序排序，分数相同按完成时间升序排序
	users := room.GetUsers()
	ranks := make([]*types.GameTimbermanRank, 0, len(users))

	for uid, score := range data.Scores {
		if u, exists := users[uid]; exists {
			if coreUser, ok := u.(*core.User); ok {
				finishTime := data.Finish[uid]
				ranks = append(ranks, &types.GameTimbermanRank{
					User:   coreUser.ConvertSimple(),
					Score:  int(score),
					Finish: finishTime,
				})
			}
		}
	}

	// 使用 sort.Slice 按分数降序排序，分数相同按完成时间升序排序
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].Score != ranks[j].Score {
			// 分数高的排前面（降序）
			return ranks[i].Score > ranks[j].Score
		}
		// 分数相同时，完成时间早的排前面（升序）
		return ranks[i].Finish < ranks[j].Finish
	})

	// 广播结算通知
	room.Broadcast(&types.GameTimbermanSettleNotify{
		Ranks:    ranks,
		Time:     int64(gameDuration.Milliseconds()),
		UserSkin: data.UserSkin,
	})

	log.Logrus().Infof("game settled: room=%s, duration=%v, ranks=%v",
		room.GetID(), gameDuration, ranks)

	// 收集用户ID列表
	userIds := make(models.Slice[string], 0, len(users))
	for uid := range users {
		userIds = append(userIds, uid)
	}

	settle := &models.GameGameTypeTimberman{
		Match: data.Match,
		Ranks: make([]*models.GameGameTypeTimbermanRank, 0, len(ranks)),
	}
	for _, v := range ranks {
		settle.Ranks = append(settle.Ranks, &models.GameGameTypeTimbermanRank{
			UserID: v.User.ID,
			Score:  int64(v.Score),
			Finish: v.Finish,
		})
	}

	tx := db.GetDefault().Begin()
	defer db.TxCommit(tx, &e)
	ictx := icontext.WithDB(ctx, tx)

	// 保存游戏历史记录
	history := &models.GameHistory{
		Name:    room.GetName(),
		Type:    t.GetGameType(),
		Status:  constants.GameStatusEnded,
		UserIds: userIds,
		Owner:   room.GetOwner(),
		Settle:  &settle,
		Extra: &models.GameExtra{
			Match: data.Match,
		},
	}
	if err := dao.GetGameHistory().Create(ictx, history); err != nil {
		log.Logrus().Errorln("failed to create game history:", err)
		return
	}

	if data.Match {
		if err := t.settleMatch(ictx, room.GetID(), data.Bot, data, history, settle); err != nil {
			log.Logrus().Errorln("failed to settle match:", err)
			return err
		}
	}
	return nil
}

func (t *Timberman) settleMatch(ctx context.Context, roomID string, bot *Bot, data *Data, history *models.GameHistory, settle *models.GameGameTypeTimberman) error {
	return nil
}

// createMatchedRoom 创建匹配成功的游戏房间
func (t *Timberman) createMatchedRoom(ctx *core.Context, matchRoom room.Roomer, user1, user2 *core.User) {
	// 生成新房间ID
	roomID := utils.Hash(user1.GetID() + user2.GetID() + time.Now().String())
	// 创建新的游戏房间
	base := &room.Base{
		ID:        roomID,
		Name:      "Timberman Game",
		Status:    constants.RoomStatusPlay,
		Type:      constants.GameTypeTimberman,
		CreatedAt: time.Now(),
		Users:     make(map[string]room.User),
		Watchers:  make(map[string]room.User),
		Metadata:  make(map[any]any),
	}

	newRoom, err := gameRoom.NewRoom().InternalCreate(ctx, base, user1, user2)
	if err != nil {
		log.Logrus().Errorln("failed to create matched room:", err)
		return
	}

	// 从匹配房间移除两个玩家
	matchRoom.RemoveUser(user1.GetID())
	matchRoom.RemoveUser(user2.GetID())

	md1, _ := matchRoom.GetMetadata(user1.GetID())
	md2, _ := matchRoom.GetMetadata(user2.GetID())

	matchRoom.SetMetadata(user1.GetID(), nil)
	matchRoom.SetMetadata(user2.GetID(), nil)

	// 将两个玩家加入新房间
	if err := newRoom.AddUser(user1); err != nil {
		log.Logrus().Errorln("failed to add user1 to room:", err)
		return
	}
	if err := newRoom.AddUser(user2); err != nil {
		log.Logrus().Errorln("failed to add user2 to room:", err)
		return
	}

	// 更新用户的房间ID
	user1.RoomID = roomID
	user2.RoomID = roomID

	// 生成游戏树
	tree := generateTree(treeMaxSize)

	data := &Data{
		RoomID:   roomID,
		Match:    true,
		Start:    time.Now(),
		End:      time.Now().Add(time.Duration(maxMatchDuration) * time.Second),
		Scores:   make(map[string]int64),
		Finish:   make(map[string]int64),
		Tree:     tree,
		UserSkin: make(map[string]int),
		MatchUserData: map[string]*MatchUserData{
			user1.GetID(): md1.(*MatchUserData),
			user2.GetID(): md2.(*MatchUserData),
		},
	}

	skins := map[int]bool{}
	for _, u := range []*core.User{user1, user2} {
		index := int(0)
		for {
			index = randUserSkin()
			if _, exists := skins[index]; !exists {
				skins[index] = true
				break
			}
		}
		data.UserSkin[u.GetID()] = index
	}

	// 初始化游戏数据
	newRoom.SetMetadata(roomID, data)

	// 转换用户信息
	users := []*models.UserSimple{
		user1.ConvertSimple(),
		user2.ConvertSimple(),
	}

	// 通知两个玩家匹配成功
	matchNotify := &types.GameTimbermanMatchSuccessNotify{
		RoomID:   roomID,
		Users:    users,
		Tree:     tree,
		End:      data.End.Unix(),
		UserSkin: data.UserSkin,
	}

	user1.Send(matchNotify)
	user2.Send(matchNotify)

	log.Logrus().Infof("matched room created: %s, users: %s, %s", roomID, user1.GetID(), user2.GetID())
}

// createMatchedRoomWithBot 创建与机器人匹配的游戏房间
func (t *Timberman) createMatchedRoomWithBot(ctx *core.Context, matchRoom room.Roomer, user *core.User, bot *Bot) {
	// 生成新房间ID
	roomID := utils.Hash(user.GetID() + bot.GetUser().GetID() + time.Now().String())

	botUser := bot.GetUser()

	// 创建新的游戏房间
	base := &room.Base{
		ID:        roomID,
		Name:      "Timberman Game (vs Bot)",
		Status:    constants.RoomStatusPlay,
		Type:      constants.GameTypeTimberman,
		CreatedAt: time.Now(),
		Users:     make(map[string]room.User),
		Watchers:  make(map[string]room.User),
		Metadata:  make(map[any]any),
	}

	newRoom, err := gameRoom.NewRoom().InternalCreate(ctx, base, user, botUser)
	if err != nil {
		log.Logrus().Errorln("failed to create matched room with bot:", err)
		return
	}

	md1, _ := matchRoom.GetMetadata(user.GetID())

	// 从匹配房间移除玩家
	matchRoom.RemoveUser(user.GetID())
	// 清理匹配元数据
	matchRoom.SetMetadata(user.GetID(), nil)

	// 将玩家和机器人加入新房间
	if err := newRoom.AddUser(user); err != nil {
		log.Logrus().Errorln("failed to add user to room:", err)
		return
	}
	if err := newRoom.AddUser(botUser); err != nil {
		log.Logrus().Errorln("failed to add bot to room:", err)
		return
	}

	// 更新用户的房间ID
	user.RoomID = roomID
	botUser.RoomID = roomID

	// 生成游戏树
	tree := generateTree(treeMaxSize)

	data := &Data{
		RoomID:   roomID,
		Match:    true,
		Start:    time.Now(),
		End:      time.Now().Add(time.Duration(maxMatchDuration) * time.Second),
		Scores:   make(map[string]int64),
		Finish:   make(map[string]int64),
		Tree:     tree,
		Bot:      bot, // 保存机器人实例
		UserSkin: make(map[string]int),
		MatchUserData: map[string]*MatchUserData{
			user.GetID():    md1.(*MatchUserData),
			botUser.GetID(): md1.(*MatchUserData),
		},
	}

	for _, u := range []*core.User{user, botUser} {
		data.UserSkin[u.GetID()] = randUserSkin()
	}

	// 初始化分数
	data.Scores[user.GetID()] = 0
	data.Scores[botUser.GetID()] = 0

	// 初始化游戏数据
	newRoom.SetMetadata(roomID, data)

	// 转换用户信息
	users := []*models.UserSimple{
		user.ConvertSimple(),
		botUser.ConvertSimple(),
	}

	// 通知玩家匹配成功
	matchNotify := &types.GameTimbermanMatchSuccessNotify{
		RoomID:   roomID,
		Users:    users,
		Tree:     tree,
		End:      data.End.Unix(),
		UserSkin: data.UserSkin,
	}

	user.Send(matchNotify)

	// 启动机器人
	bot.Start(newRoom, data)

	log.Logrus().Infof("matched room with bot created: %s, user: %s, bot: %s", roomID, user.GetID(), botUser.GetID())
}
