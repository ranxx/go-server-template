package constants

// Metadata key
const (
	MetadataUserIDKey = "user-id"
)

// GameType 游戏类型
type GameType int64

// GameType 游戏类型枚举
const (
	GameTypeUnknown         GameType = iota // 0 - 未知类型
	GameTypeSanXiao                         // 1 - 三消游戏
	GameTypeTurnTable                       // 2 - 转盘游戏
	GameTypeTurnTableSingle                 // 3 - 单人转盘游戏
	GameTypeCoin                            // 4 - 猜硬币游戏
	GameTypePoker                           // 5 - 德州扑克
	GameTypeTimberman                       // 6 - 伐木游戏
	GameTypeBombBunny                       // 7 - 炸弹兔
)

// IsValid 检查游戏类型是否有效
func (gt GameType) IsValid() bool {
	switch gt {
	case GameTypeSanXiao,
		GameTypeTurnTable,
		GameTypeTurnTableSingle,
		GameTypeCoin,
		GameTypePoker,
		GameTypeTimberman,
		GameTypeBombBunny:
		return true
	}
	return false
}

// RoomStatus 房间状态
type RoomStatus int64

// RoomStatus 房间状态枚举
const (
	RoomStatusDefault RoomStatus = iota // 0 - 默认状态，等待中
	RoomStatusSelect                    // 1 - 选择游戏
	RoomStatusPlay                      // 2 - 游戏中
	RoomStatusEnd                       // 3 - 游戏结束
)

// GameStatus 游戏状态
type GameStatus int64

// GameStatus 游戏状态枚举
const (
	GameStatusDefault    GameStatus = iota // 0 - 默认状态
	GameStatusInProgress                   // 1 - 游戏进行中
	GameStatusEnded                        // 2 - 游戏结束
)
