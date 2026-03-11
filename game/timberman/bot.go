package timberman

import (
	"math/rand"
	"net"
	"time"

	"github.com/ranxx/go-server-template/game/core"
	"github.com/ranxx/go-server-template/internal/bot"
	"github.com/ranxx/go-server-template/internal/cache"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/room"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// 给匹配不到的人生成一个机器人 组成 1v1 的对战
// 机器人会根据一定的规则进行游戏

// Bot 机器人
type Bot struct {
	user       *core.User
	room       room.Roomer
	data       *Data
	difficulty string // 难度: easy, medium, hard
	stopChan   chan bool
}

// NewBot 创建机器人
func NewBot(difficulty string) *Bot {
	u := bot.GetRandom()
	// 创建机器人用户
	botUser := &core.User{
		User: &cache.User{
			User: *u,
		},
		Connection: newBotConnection(u.UUID), // 机器人没有真实连接
		RoomID:     "",
		Bot:        true, // 标记为机器人
	}

	botUser.Connection.SetMetadata(constants.MetadataUserIDKey, botUser.GetID())

	return &Bot{
		user:       botUser,
		difficulty: difficulty,
		stopChan:   make(chan bool),
	}
}

// GetUser 获取机器人的用户对象
func (b *Bot) GetUser() *core.User {
	return b.user
}

// Start 启动机器人，开始自动游戏
func (b *Bot) Start(room room.Roomer, data *Data) {
	b.room = room
	b.data = data

	// 启动机器人游戏逻辑
	go b.run()
}

// Stop 停止机器人
func (b *Bot) Stop() {
	close(b.stopChan)
}

// run 机器人运行逻辑
func (b *Bot) run() {
	// 等待游戏开始
	for {
		select {
		case <-b.stopChan:
			return
		default:
			if b.data.IsStart {
				goto gameLoop
			}
			time.Sleep(100 * time.Millisecond)
		}
	}

gameLoop:
	// 根据难度设置机器人的反应时间和准确率
	var minInterval, maxInterval time.Duration
	var accuracy float64

	switch b.difficulty {
	case "easy":
		minInterval = 800 * time.Millisecond
		maxInterval = 1500 * time.Millisecond
		accuracy = 0.7 // 70% 准确率
	case "medium":
		minInterval = 500 * time.Millisecond
		maxInterval = 1000 * time.Millisecond
		accuracy = 0.85 // 85% 准确率
	case "hard":
		minInterval = 150 * time.Millisecond
		maxInterval = 300 * time.Millisecond
		accuracy = 0.95 // 95% 准确率
	default:
		minInterval = 500 * time.Millisecond
		maxInterval = 1000 * time.Millisecond
		accuracy = 0.85
	}

	// 游戏循环
	for {
		select {
		case <-b.stopChan:
			return
		default:
			// 检查游戏是否结束
			if b.room.GetStatus() == constants.RoomStatusEnd {
				return
			}

			// 检查是否超时
			if time.Now().After(b.data.End) {
				return
			}

			// 获取当前分数
			currentScore := b.data.Scores[b.user.GetID()]
			if currentScore >= maxScoreToWin {
				return
			}

			// 随机等待时间（模拟人类反应）
			interval := minInterval + time.Duration(rand.Int63n(int64(maxInterval-minInterval)))
			time.Sleep(interval)

			// 获取当前应该砍的树枝位置
			treeIndex := currentScore
			if treeIndex >= int64(len(b.data.Tree.Tree)) {
				// 树已经砍完了
				continue
			}

			branch := b.data.Tree.Tree[treeIndex]

			// 根据准确率决定是否做出正确操作
			var action types.GameTimbermanAction
			isMistake := false
			if rand.Float64() < accuracy {
				// 正确操作
				if *branch == types.GameTimbermanActionLeft {
					action = types.GameTimbermanActionRight
				} else if *branch == types.GameTimbermanActionRight {
					action = types.GameTimbermanActionLeft
				} else {
					// 没有树枝，随机选择
					if rand.Intn(2) == 0 {
						action = types.GameTimbermanActionLeft
					} else {
						action = types.GameTimbermanActionRight
					}
				}
			} else {
				// 错误操作（低概率）
				isMistake = true
				if *branch == types.GameTimbermanActionLeft {
					action = types.GameTimbermanActionLeft // 故意选错
				} else if *branch == types.GameTimbermanActionRight {
					action = types.GameTimbermanActionRight // 故意选错
				} else {
					// 没有树枝，就不停顿
					isMistake = false
					if rand.Intn(2) == 0 {
						action = types.GameTimbermanActionLeft
					} else {
						action = types.GameTimbermanActionRight
					}
				}
			}

			// 执行操作并广播
			b.performAction(action, isMistake)

			// 如果是误操作，停顿2秒
			if isMistake {
				time.Sleep(2 * time.Second)
			}
		}
	}
}

// performAction 执行操作并广播给其他玩家
func (b *Bot) performAction(action types.GameTimbermanAction, isMistake bool) {
	// 更新分数
	if (action == types.GameTimbermanActionLeft || action == types.GameTimbermanActionRight) && !isMistake {
		b.data.Scores[b.user.GetID()]++
		b.data.Finish[b.user.GetID()] = time.Since(b.data.Start.Add(prepareDuration * time.Second)).Milliseconds()
	}

	if isMistake {
		log.Logrus().Infof("Bot %s made a mistake on action: %d, score: %d",
			b.user.Name, action, b.data.Scores[b.user.GetID()])
		action = types.GameTimbermanActionStun // 误操作视为眩晕
	}

	// 广播给房间内的其他玩家
	b.room.Broadcast(&types.GameTimbermanActionNotify{
		RoomID: b.room.GetID(),
		UserID: b.user.GetID(),
		Action: action,
	})

	log.Logrus().Infof("Bot %s performed action: %d, score: %d",
		b.user.Name, action, b.data.Scores[b.user.GetID()])
}

// botConnection 实现 ws.Connection 接口，作为机器人的连接占位符
type botConnection struct {
	id       string
	metadata map[any]any
}

func newBotConnection(id string) *botConnection {
	return &botConnection{
		id:       id,
		metadata: make(map[any]any),
	}
}

func (bc *botConnection) GetID() string {
	return bc.id
}

func (bc *botConnection) SetID(id string) {
}

func (bc *botConnection) GetMetadata(key any) (any, bool) {
	val, ok := bc.metadata[key]
	return val, ok
}

func (bc *botConnection) GetMetadatas() map[any]any {
	return bc.metadata
}

func (bc *botConnection) SetMetadata(key any, value any) {
	bc.metadata[key] = value
}

func (bc *botConnection) Send(data any) error {
	// 机器人不需要发送消息
	return nil
}

func (bc *botConnection) Close() error {
	return nil
}

func (bc *botConnection) IsClosed() bool {
	return false
}

func (bc *botConnection) GetRemoteAddr() net.Addr {
	return nil
}

func (bc *botConnection) GetConnectedAt() time.Time {
	return time.Now()
}
