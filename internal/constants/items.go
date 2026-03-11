package constants

// BalanceReason 余额变动类型
type BalanceReason int64

// BalanceReason 余额变动类型枚举
const (
	// 通用类型 [0 - 50)
	BalanceReasonAirdrop BalanceReason = 0 // 0 - 空投奖励
	BalanceReasonDeposit BalanceReason = 1 // 1 - 充值
	BalanceReasonGift    BalanceReason = 2 // 2 - 赠送

	// 游戏相关 [50 - 100)
	BalanceReasonGamePay  BalanceReason = 50 // 50 - 游戏支付
	BalanceReasonGameWin  BalanceReason = 51 // 51 - 游戏赢得
	BalanceReasonGameLoss BalanceReason = 52 // 52 - 游戏输掉

	// 炸弹 [100 - 150)
	BalanceReasonBombCreate BalanceReason = 100 // 100 - 创建炸弹
	BalanceReasonBombGrab   BalanceReason = 101 // 101 - 抢炸弹
)

// IsValid 检查余额变动类型是否有效
func (br BalanceReason) IsValid() bool {
	switch br {
	case
		BalanceReasonAirdrop,
		BalanceReasonDeposit,
		BalanceReasonGameWin,
		BalanceReasonGameLoss,
		BalanceReasonGamePay,
		BalanceReasonBombCreate,
		BalanceReasonBombGrab:
		return true
	}
	return false
}

// Item 道具类型
type Item int64

// Item 道具类型枚举
const (
	ItemUnknown Item = iota // 0 - 未知
	ItemDiamond Item = 1    // 1 - 钻石 Diamond
)
