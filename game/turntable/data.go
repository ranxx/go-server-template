package turntable

import (
	"time"
)

// Data 转盘数据
type Data struct {
	RoomID string
	Loser  string    // 输的用户ID
	Winers []string  // 赢的用户ID列表
	Start  time.Time // 开始时间
}
