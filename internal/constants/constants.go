package constants

// constants
const (
	DefaultNamePrefix          = "user"
	DefaultNameMinLen          = 8
	DefaultNameMaxLen          = 15
	SetNameMinLen              = 4
	SetNameMaxLen              = 32
	DefaultNameJoin            = "_"
	DefaultNameSuffixHashLen   = 5
	DefaultPageSize            = 20
	DefaultHeaderAuthorization = "Authorization"
	RobotUUIDPrefix            = "019b4ee9-a9b7-7405-8ec5-cc45a7c"
)

// UserType user type
type UserType int64

// UserType user type
const (
	UserTypeDefault UserType = 0      // 0-default
	UserTypeUser    UserType = 1 << 0 // 1-user
	UserTypeRobot   UserType = 1 << 1 // 2-robot
	UserTypeAdmin   UserType = 1 << 2 // 4-admin
	UserTypeSuper   UserType = 1 << 3 // 8-super
)

// IsValid check if UserType is valid
func (u UserType) IsValid() bool {
	switch u {
	case
		UserTypeUser,
		UserTypeRobot,
		UserTypeAdmin,
		UserTypeSuper:
		return true
	}
	return false
}

// CardStatus bank status
type CardStatus string

// CardStatus bank status
const (
	CardStatusPending     CardStatus = "pending"
	CardStatusActive      CardStatus = "active"
	CardStatusError       CardStatus = "error"
	CardStatusDeactivated CardStatus = "deactivated"
)

// IsValid check if CardStatus is valid
func (c CardStatus) IsValid() bool {
	switch c {
	case CardStatusPending, CardStatusActive, CardStatusError, CardStatusDeactivated:
		return true
	}
	return false
}

// ChainType chain type
type ChainType string

// ChainType chain type
const (
	ChainTypeEthereum ChainType = "ethereum"
	ChainTypeSepolia  ChainType = "sepolia"
	ChainTypeMegaeth  ChainType = "megaeth"
	ChainTypeBase     ChainType = "base"

	ChainTypeDefault = ChainTypeMegaeth
)

// IsValid 检查链类型是否有效
func (ct ChainType) IsValid() bool {
	switch ct {
	case
		ChainTypeEthereum,
		ChainTypeSepolia,
		ChainTypeMegaeth,
		ChainTypeBase:
		return true
	}
	return false
}

// CoinType stablecoin type
type CoinType string

// CoinType stablecoin type
const (
	CoinTypeUSDM CoinType = "USDM"
	CoinTypeUSDT CoinType = "USDT"
	CoinTypeUSDC CoinType = "USDC"
)

// WalletProvider wallet provider
type WalletProvider string

// WalletProvider wallet provider
const (
	WalletProviderPrivy WalletProvider = "privy"
)

// RewardType reward type
type RewardType int64

// RewardType reward type
const (
	RewardTypeDefault RewardType = 0
)

// WebhookType webhook type
type WebhookType int64

// WebhookType webhook type
const (
	WebhookTypeDefault WebhookType = 0 // 默认类型 Privy
	WebhookTypeOlive   WebhookType = 1 // Olive 类型
)

// WebhookEventType webhook event type
type WebhookEventType string

// WebhookEventType webhook event type
const (
	WebhookEventTypeOliveTransaction WebhookEventType = "olive.transaction"
)

// PayType 充值类型
type PayType int64

// PayType 充值类型枚举
const (
	PayTypeUnknown PayType = iota
	PayTypeCrypto
	PayTypeApple
	PayTypeSystem
)

// IsValid 检查充值类型是否有效
func (p PayType) IsValid() bool {
	switch p {
	case PayTypeCrypto,
		PayTypeApple,
		PayTypeSystem:
		return true
	}
	return false
}

// SpecialAccessCodes special access codes
var SpecialAccessCodes = map[string]int64{
	// "code01": 1,
	// "code02": 2,
	// "code03": 3,
}
