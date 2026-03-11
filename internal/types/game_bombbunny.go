package types

import "github.com/ranxx/go-server-template/internal/models"

// GameBombBunnyRequest 炸弹兔请求
type GameBombBunnyRequest struct {
	ID string `json:"id"` // bomb id
}

// GameBombBunnyResponse 炸弹兔响应
type GameBombBunnyResponse struct {
	Users []*models.UserSimple `json:"users"` // 对战用户信息列表
}

// GameBombBunnyConfigRequest 炸弹兔配置请求
type GameBombBunnyConfigRequest struct {
}

// GameBombBunnyConfigResponse 炸弹兔配置响应
type GameBombBunnyConfigResponse struct {
	Round1DurationMin     int64 `json:"round1_duration_min"`      // 第一轮最短时长，单位秒
	Round1DurationMax     int64 `json:"round1_duration_max"`      // 第一轮最长时长，单位秒
	Round2DurationMin     int64 `json:"round2_duration_min"`      // 第二轮最短时长，单位秒
	Round2DurationMax     int64 `json:"round2_duration_max"`      // 第二轮最大时长，单位秒
	BombTrajectoryTimeMin int64 `json:"bomb_trajectory_time_min"` // 炸弹轨迹时长最小值，单位毫秒
	BombTrajectoryTimeMax int64 `json:"bomb_trajectory_time_max"` // 炸弹轨迹时长最大值，单位毫秒
	BotReactionTimeMin    int64 `json:"bot_reaction_time_min"`    // bot 反应时间范围，单位毫秒
	BotReactionTimeMax    int64 `json:"bot_reaction_time_max"`    // bot 反应时间范围，单位毫秒
}

// GameBombBunnyResultRequest 炸弹兔结果请求
type GameBombBunnyResultRequest struct {
	ID  string `json:"id"`  // bomb id
	Win bool   `json:"win"` // 是否获胜
}

// GameBombBunnyResultResponse 炸弹兔结果响应
type GameBombBunnyResultResponse struct {
}
