package timberman

import (
	"math/rand"
	"time"

	"github.com/ranxx/go-server-template/internal/types"
)

// Data 转盘数据
type Data struct {
	RoomID        string
	Match         bool             // 是否为匹配模式
	Start         time.Time        // 开始时间
	End           time.Time        // 结束时间
	Scores        map[string]int64 // 用户分数
	Finish        map[string]int64 // 用户完成时间，秒
	Rank          []string         // 排名用户ID列表
	Tree          *types.TimbermanTree
	IsStart       bool
	Bot           *Bot                      // 机器人实例
	UserSkin      map[string]int            // 用户皮肤设置 0红 1蓝 2绿 3紫 4黄
	MatchUserData map[string]*MatchUserData // 匹配模式下用户数据
}

// MatchUserData 匹配用户数据
type MatchUserData struct {
	JoinTime time.Time // 加入匹配队列时间
}

func randUserSkin() int {
	// 随机生成0-4的整数，代表皮肤颜色
	return rand.Intn(5)
}

func generateTree(max int64) *types.TimbermanTree {
	// 生成树结构, 伐木工游戏的树结构生成逻辑，任意两个有树枝的节点之间至少间隔一个空节点
	if max <= 0 {
		max = 120
	}

	// 使用当前时间初始化随机数种子
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	tree := &types.TimbermanTree{
		Tree: make([]*types.GameTimbermanAction, max),
	}

	// 第一节随机生成
	lastAction := randomBranchActionWithRng(rng)
	none := types.GameTimbermanActionNone
	tree.Tree[0] = &none
	tree.Tree[1] = &none
	tree.Tree[2] = &none

	// 从第二节开始，确保任意两个有树枝的节点之间至少间隔一个空节点
	for i := int64(3); i < max; i++ {
		action := randomBranchActionWithRng(rng)

		// 如果上一节有树枝（左或右），当前节必须是空节点
		if lastAction == types.GameTimbermanActionLeft || lastAction == types.GameTimbermanActionRight {
			action = types.GameTimbermanActionNone
		}

		tree.Tree[i] = &action
		lastAction = action
	}

	return tree
}

// randomBranchActionWithRng 使用指定的随机数生成器生成树枝位置
func randomBranchActionWithRng(rng *rand.Rand) types.GameTimbermanAction {
	// 40% 左树枝, 40% 右树枝, 20% 无树枝
	r := rng.Intn(100)
	if r < 40 {
		return types.GameTimbermanActionLeft
	} else if r < 80 {
		return types.GameTimbermanActionRight
	}
	return types.GameTimbermanActionNone
}
