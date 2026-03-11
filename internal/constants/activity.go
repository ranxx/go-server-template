package constants

// ActivityType 活动类型
type ActivityType string

// ActivityTypeAuction 竞拍活动
const (
	ActivityAccountCreated ActivityType = "account-created" // 账号创建
	ActivityWalletAirdrop  ActivityType = "wallet-airdrop"  // 钱包空投
	ActivityTypeGame       ActivityType = "game"            // 游戏
	ActivityTypeBombCreate ActivityType = "bomb-create"     // 创建炸弹
	ActivityTypeBombGrab   ActivityType = "bomb-grab"       // 炸弹抢夺
	ActivityTypeAuctionBid ActivityType = "auction-bid"     // 竞拍活动
)

// IsValid 检查活动类型是否有效
func (a ActivityType) IsValid() bool {
	switch a {
	case
		ActivityAccountCreated,
		ActivityWalletAirdrop,
		ActivityTypeGame,
		ActivityTypeBombCreate,
		ActivityTypeBombGrab,
		ActivityTypeAuctionBid:
		return true
	}
	return false
}
