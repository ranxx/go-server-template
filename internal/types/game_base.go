package types

import (
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/message"
)

// var GameMsgs = map[any]GameBase{}
var (
	GameDefaultCoder = message.DefaultJSON()
)

// GameMsgs 游戏消息映射
var GameMsgs = map[uint16]GameBase{}

// GameBase 游戏基础结构
type GameBase struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"`
	Desc string `json:"desc"`
	Data any    `json:"msg"`
}

func register(kind, desc string, msg any) {
	msgid := GameDefaultCoder.RegisterByGroup(kind, msg)
	GameMsgs[msgid] = GameBase{
		ID:   int64(msgid),
		Kind: kind,
		Desc: desc,
		Data: msg,
	}
}

func registerDefault(kind, desc string, msg any) {
	msgid := GameDefaultCoder.Register(msg)
	GameMsgs[msgid] = GameBase{
		ID:   int64(msgid),
		Kind: kind,
		Desc: desc,
		Data: msg,
	}
}

// GameErrorResponse 游戏错误响应
type GameErrorResponse struct {
	Code    errors.ErrNumber `json:"code"`
	Message string           `json:"message"`
}

// GameTestEchoRequest 测试 Echo 请求
type GameTestEchoRequest struct {
	Echo string `json:"echo"`
}

// GameTestEchoResponse 测试 Echo 响应
type GameTestEchoResponse struct {
	Echo string `json:"echo"`
}

// GameLoginRequest 游戏登录请求
type GameLoginRequest struct {
	Token string `json:"token"`
}

// GameLoginResponse 游戏登录响应
type GameLoginResponse struct {
}

// GameHeartbeatRequest 心跳请求
type GameHeartbeatRequest struct {
}

// GameHeartbeatResponse 心跳响应
type GameHeartbeatResponse struct {
	Now int64 `json:"now"` // 服务器当前时间戳 毫秒
}

func init() {
	// 创建分组
	_ = GameDefaultCoder.NewGroup("base", 0)
	_ = GameDefaultCoder.NewGroup("room", 100)
	_ = GameDefaultCoder.NewGroup("turntable", 200)
	_ = GameDefaultCoder.NewGroup("timberman", 300)
	_ = GameDefaultCoder.NewGroup("auction", 400)

	registerDefault("error", "错误响应", &GameErrorResponse{})
	registerDefault("base", "游戏登录请求", &GameLoginRequest{})
	registerDefault("base", "游戏登录响应", &GameLoginResponse{})
	registerDefault("base", "心跳请求", &GameHeartbeatRequest{})
	registerDefault("base", "心跳响应", &GameHeartbeatResponse{})
	register("room", "创建房间请求", &GameRoomCreateRequest{})
	register("room", "创建房间返回", &GameRoomCreateResponse{})
	register("room", "加入房间请求", &GameRoomJoinRequest{})
	register("room", "加入房间返回", &GameRoomJoinResponse{})
	register("room", "加入房间通知", &GameRoomJoinNotify{})
	register("room", "离开房间请求", &GameRoomLeaveRequest{})
	register("room", "离开房间返回", &GameRoomLeaveResponse{})
	register("room", "离开房间通知", &GameRoomLeaveNotify{})
	register("room", "解散房间请求", &GameRoomDismissRequest{})
	register("room", "解散房间返回", &GameRoomDismissResponse{})
	register("room", "解散房间通知", &GameRoomDismissNotify{})
	register("room", "选择游戏请求", &GameRoomSelectGameRequest{})
	register("room", "选择游戏返回", &GameRoomSelectGameResponse{})
	register("room", "选择游戏通知", &GameRoomSelectGameNotify{})
	register("room", "修改房间信息请求", &GameRoomModifyRequest{})
	register("room", "修改房间信息返回", &GameRoomModifyResponse{})
	register("room", "修改房间信息通知", &GameRoomModifyNotify{})
	register("room", "获取房间列表请求", &GameRoomListRequest{})
	register("room", "获取房间列表返回", &GameRoomListResponse{})
	register("room", "开始选择游戏请求", &GameRoomStartSelectGameRequest{})
	register("room", "开始选择游戏返回", &GameRoomStartSelectGameResponse{})
	register("room", "开始选择游戏通知", &GameRoomStartSelectGameNotify{})
	register("turntable", "转盘开始请求", &GameTurntableCreateRequest{})
	register("turntable", "转盘开始返回", &GameTurntableCreateResponse{})
	register("turntable", "转盘开始通知", &GameTurntableCreateNotify{})
	register("turntable", "转盘结算通知", &GameTurntableSettleNotify{})
	register("turntable", "转盘游戏开始请求", &GameTurntableStartRequest{})
	register("turntable", "转盘游戏开始返回", &GameTurntableStartResponse{})
	register("turntable", "转盘游戏开始通知", &GameTurntableStartNotify{})
	register("timberman", "伐木匹配请求", &GameTimbermanMatchRequest{})
	register("timberman", "伐木匹配返回", &GameTimbermanMatchResponse{})
	register("timberman", "伐木匹配成功通知", &GameTimbermanMatchSuccessNotify{})
	register("timberman", "伐木开始请求 (房间)", &GameTimbermanCreateRequest{})
	register("timberman", "伐木开始返回 (房间)", &GameTimbermanCreateResponse{})
	register("timberman", "伐木开始通知 (房间)", &GameTimbermanCreateNotify{})
	register("timberman", "伐木游戏开始通知", &GameTimbermanStartNotify{})
	register("timberman", "伐木游戏操作请求", &GameTimbermanActionRequest{})
	register("timberman", "伐木游戏操作返回", &GameTimbermanActionResponse{})
	register("timberman", "伐木游戏操作通知", &GameTimbermanActionNotify{})
	register("timberman", "伐木结算通知", &GameTimbermanSettleNotify{})
	register("timberman", "伐木单人结算通知", &GameTimbermanSettleOneNotify{})
}
