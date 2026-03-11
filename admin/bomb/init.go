package bomb

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/tasker"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
	"github.com/shopspring/decimal"
)

var (
	_bombActivityService = &bombActivityService{
		mm:  map[int64]*models.BombActivity{},
		l:   &sync.Mutex{},
		ids: map[string]int64{},
	}
)

type bombActivityService struct {
	mm  map[int64]*models.BombActivity
	l   sync.Locker
	ids map[string]int64
}

// Init 初始化炸弹模块
func Init() {
	_bombActivityService.Load()

	// 定时加载
	id, _ := tasker.Get().AddFunc("@every 300s", func() {
		_bombActivityService.Load()
	})
	_bombActivityService.ids["load"] = id

	// 定时器每分钟检查一次间隔秒数的任务
	id, _ = tasker.Get().AddFunc("@every 60s", func() {
		_bombActivityService.checkIntervalTasks()
	})
	_bombActivityService.ids["check"] = id
	_bombActivityService.checkIntervalTasks()
}

func (s *bombActivityService) Load() {
	s.l.Lock()
	defer s.l.Unlock()

	items, _, err := dao.GetBombActivity().List(context.Background(), map[string]interface{}{
		"enabled": true,
	}, -1, -1, "")
	if err != nil {
		log.Logrus().Errorln("加载炸弹活动失败:", err)
		return
	}

	newMap := map[int64]*models.BombActivity{}
	for _, item := range items {
		newMap[item.ID] = item

		// 如果内存中不存在或已更新，则重新注册 cron 任务
		if old, ok := s.mm[item.ID]; !ok || old.Period != item.Period {
			s.registerCronTask(item)
		}
	}

	// 清理已经不存在的活动
	for id := range s.mm {
		if _, ok := newMap[id]; !ok {
			if taskID, exists := s.ids[fmt.Sprintf("activity_%d", id)]; exists {
				tasker.Get().Remove(taskID)
				delete(s.ids, fmt.Sprintf("activity_%d", id))
			}
		}
	}

	s.mm = newMap
	for _, item := range s.mm {
		log.Logrus().Infof("加载炸弹活动: ID=%d, Period=%s, IntervalSeconds=%d", item.ID, item.Period, item.IntervalSeconds)
	}
}

func (s *bombActivityService) registerCronTask(item *models.BombActivity) {
	key := fmt.Sprintf("activity_%d", item.ID)
	// 如果是间隔秒数，不通过 cron 注册，由 checkIntervalTasks 处理
	if item.IntervalSeconds > 0 {
		if taskID, exists := s.ids[key]; exists {
			tasker.Get().Remove(taskID)
			delete(s.ids, key)
		}
		return
	}

	// 尝试作为 crontab 注册
	taskID, err := tasker.Get().AddFunc(item.Period, func() {
		s.executeBombing(item.ID)
	})
	if err != nil {
		log.Logrus().Errorf("活动 %d 注册 cron 失败: %v", item.ID, err)
	} else {
		// 如果之前有任务，先移除
		if oldTaskID, exists := s.ids[key]; exists {
			tasker.Get().Remove(oldTaskID)
		}
		s.ids[key] = taskID
	}
}

func (s *bombActivityService) checkIntervalTasks() {
	s.l.Lock()
	activities := make([]*models.BombActivity, 0, len(s.mm))
	for _, activity := range s.mm {
		activities = append(activities, activity)
	}
	s.l.Unlock()

	now := time.Now().Unix()
	for _, activity := range activities {
		if activity.IntervalSeconds <= 0 {
			continue
		}

		// 检查活动时间范围
		if activity.StartAt > 0 && now < activity.StartAt {
			continue
		}
		if activity.EndAt > 0 && now > activity.EndAt {
			continue
		}

		// 检查间隔
		if now-activity.LastAt >= activity.IntervalSeconds {
			s.executeBombing(activity.ID)
		}
	}
}

func (s *bombActivityService) executeBombing(activityID int64) {
	ctx := context.Background()
	s.l.Lock()
	activity, ok := s.mm[activityID]
	s.l.Unlock()

	if !ok || !activity.Enabled {
		return
	}

	now := time.Now().Unix()
	// 活动结束检查
	if activity.EndAt > 0 && now > activity.EndAt {
		return
	}

	if activity.Total <= 0 || activity.Amount <= 0 || activity.Limit <= 0 {
		return
	}

	log.Logrus().Infof("开始执行炸弹活动: %d", activityID)

	// 获取所有用户或指定用户
	var userIDs []string
	if len(activity.UserIds) > 0 {
		userIDs = activity.UserIds
	} else {
		// 分批获取全量用户，防止 OOM
		var err error
		userIDs, err = s.getAllUserIDs(ctx)
		if err != nil {
			log.Logrus().Errorf("获取用户列表失败: %v", err)
			return
		}
	}

	amount := decimal.NewFromInt(activity.Amount)
	bombs := make([]*models.Bomb, 0, len(userIDs))
	for _, senderID := range userIDs {
		// 为每个发送者创建炸弹
		for i := int64(0); i < activity.Total; i++ {
			bombID := utils.GenerateUUID()
			bomb := &models.Bomb{
				BaseV2: db.BaseV2{
					ID: bombID,
				},
				HashID:     utils.Hash(bombID),
				UserID:     senderID,
				Amount:     &amount,
				Pay:        &decimal.Zero,
				Total:      activity.Limit,
				GameType:   constants.GameTypeBombBunny,
				PayType:    constants.PayTypeSystem,
				ActivityID: activityID,
			}
			bombs = append(bombs, bomb)
		}
	}

	if len(bombs) > 0 {
		if err := dao.GetBomb().Create(ctx, bombs...); err != nil {
			log.Logrus().Errorf("批量创建炸弹失败 (Activity: %d): %v", activityID, err)
		}
	}

	// 更新最后执行时间
	activity.LastAt = now
	if err := dao.GetBombActivity().Update(ctx, activity); err != nil {
		log.Logrus().Errorf("更新活动最后执行时间失败: %v", err)
	}
}

func (s *bombActivityService) getAllUserIDs(ctx context.Context) ([]string, error) {
	var allIDs []string
	page := int64(1)
	size := int64(1000)

	for {
		users, _, err := dao.GetUser().List(ctx, map[string]any{"type": constants.UserTypeUser}, page, size)
		if err != nil {
			return nil, err
		}
		if len(users) == 0 {
			break
		}
		for _, u := range users {
			allIDs = append(allIDs, u.UUID)
		}
		if int64(len(users)) < size {
			break
		}
		page++
	}
	return allIDs, nil
}
