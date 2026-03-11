package types

import (
	"github.com/ranxx/go-server-template/internal/models"
)

// TimbermanTree 砍树游戏树结构
type TimbermanTree struct {
	Tree []*GameTimbermanAction `json:"tree"` // 树节点列表
}

// GameTimbermanMatchRequest 匹配请求
type GameTimbermanMatchRequest struct {
}

// GameTimbermanMatchResponse 匹配返回
type GameTimbermanMatchResponse struct {
}

// GameTimbermanMatchCancelRequest 取消匹配请求
type GameTimbermanMatchCancelRequest struct {
}

// GameTimbermanMatchCancelResponse 取消匹配响应
type GameTimbermanMatchCancelResponse struct {
}

// GameTimbermanMatchSuccessNotify 匹配成功通知
type GameTimbermanMatchSuccessNotify struct {
	RoomID   string               `json:"room_id"`   // 房间id
	Users    []*models.UserSimple `json:"users"`     // 用户
	Tree     *TimbermanTree       `json:"tree"`      // 树结构
	End      int64                `json:"end"`       // 结束时间，时间戳，秒
	UserSkin map[string]int       `json:"user_skin"` // 用户皮肤设置 0红 1蓝 2绿 3紫 4黄
}

// GameTimbermanCreateRequest 创建游戏请求
type GameTimbermanCreateRequest struct {
	RoomID string `json:"room_id"` // 房间id
}

// GameTimbermanCreateResponse 创建游戏响应
type GameTimbermanCreateResponse struct {
	RoomID   string         `json:"room_id"`   // 房间id
	Tree     *TimbermanTree `json:"tree"`      // 树结构
	End      int64          `json:"end"`       // 结束时间，时间戳，秒
	UserSkin map[string]int `json:"user_skin"` // 用户皮肤设置 0红 1蓝 2绿 3紫 4黄
}

// GameTimbermanCreateNotify 创建游戏通知
type GameTimbermanCreateNotify struct {
	RoomID   string         `json:"room_id"`   // 房间id
	UserID   string         `json:"user_id"`   // 用户id
	Tree     *TimbermanTree `json:"tree"`      // 树结构
	End      int64          `json:"end"`       // 结束时间，时间戳，秒
	UserSkin map[string]int `json:"user_skin"` // 用户皮肤设置 0红 1蓝 2绿 3紫 4黄
}

// GameTimbermanStartNotify 开始游戏通知
type GameTimbermanStartNotify struct {
	RoomID string `json:"room_id"` // 房间id
	End    int64  `json:"end"`     // 结束时间，时间戳，秒
}

// GameTimbermanAction 操作类型
type GameTimbermanAction int

// GameTimbermanAction 操作类型枚举
const (
	GameTimbermanActionNone  GameTimbermanAction = 0 // 无操作
	GameTimbermanActionLeft  GameTimbermanAction = 1 // 左
	GameTimbermanActionRight GameTimbermanAction = 2 // 右
	GameTimbermanActionStun  GameTimbermanAction = 3 // 眩晕
)

// GameTimbermanActionRequest 操作请求
type GameTimbermanActionRequest struct {
	RoomID string              `json:"room_id"` // 房间id
	Action GameTimbermanAction `json:"action"`  // 操作
	Index  int                 `json:"index"`   // 树节点索引
}

// GameTimbermanActionResponse 操作响应
type GameTimbermanActionResponse struct {
	RoomID string              `json:"room_id"` // 房间id
	Action GameTimbermanAction `json:"action"`  // 操作
	Index  int                 `json:"index"`   // 树节点索引
}

// GameTimbermanActionNotify 操作通知
type GameTimbermanActionNotify struct {
	RoomID    string              `json:"room_id"`    // 房间id
	UserID    string              `json:"user_id"`    // 用户id
	Action    GameTimbermanAction `json:"action"`     // 操作
	UserScore map[string]int64    `json:"user_score"` // 用户分数
	Index     int                 `json:"index"`      // 树节点索引
}

// GameTimbermanRank 砍树游戏排名
type GameTimbermanRank struct {
	User   *models.UserSimple `json:"user"`   // 用户
	Score  int                `json:"score"`  // 分数
	Finish int64              `json:"finish"` // 完成时间，秒
}

// GameTimbermanSettleNotify 结算通知
type GameTimbermanSettleNotify struct {
	Ranks    []*GameTimbermanRank `json:"ranks"`     // 排名列表
	Time     int64                `json:"time"`      // 游戏时长，单位毫秒
	UserSkin map[string]int       `json:"user_skin"` // 用户皮肤设置 0红 1蓝 2绿 3紫 4黄
}

// GameTimbermanSettleOneNotify 单个玩家结算通知
type GameTimbermanSettleOneNotify struct {
	Rank  int64                `json:"rank"`  // 玩家排名
	Ranks []*GameTimbermanRank `json:"ranks"` // 排名列表
	Time  int64                `json:"time"`  // 游戏时长，单位毫秒
}
