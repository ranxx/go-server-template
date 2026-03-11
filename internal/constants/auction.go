package constants

// AuctionStage 拍卖阶段
type AuctionStage int64

// AuctionStage 拍卖阶段
const (
	AuctionStageDefault   AuctionStage = 0 // 默认阶段
	AuctionStageLaunchpad AuctionStage = 1 // 发射台阶段
	AuctionStageRace      AuctionStage = 2 // 竞赛阶段
)

// IsValid 检查拍卖阶段是否有效
func (a AuctionStage) IsValid() bool {
	switch a {
	case
		AuctionStageDefault,
		AuctionStageLaunchpad,
		AuctionStageRace:
		return true
	}
	return false
}

// AuctionStatus 拍卖状态
type AuctionStatus int64

// AuctionStatus 拍卖状态
const (
	AuctionStatusPending    AuctionStatus = 0 // 待开始
	AuctionStatusInProgress AuctionStatus = 1 // 进行中
	AuctionStatusEnded      AuctionStatus = 2 // 已结束
)

// IsValid 检查拍卖状态是否有效
func (a AuctionStatus) IsValid() bool {
	switch a {
	case
		AuctionStatusPending,
		AuctionStatusInProgress,
		AuctionStatusEnded:
		return true
	}
	return false
}

// AuctionResultReason 拍卖结果原因
type AuctionResultReason int64

// AuctionResultReason 拍卖结果原因
const (
	AuctionResultReasonDefault AuctionResultReason = 0 // 默认值
	AuctionResultSniped        AuctionResultReason = 1 // 被狙击 赢得拍卖
	AuctionResultTimeEnded     AuctionResultReason = 2 // 时间结束
	AuctionResultPriceCap      AuctionResultReason = 3 // 价格上限
)

// AuctionBidStage 拍卖阶段
type AuctionBidStage int64

// AuctionBidStage 拍卖阶段
const (
	AuctionBidStageEarly AuctionBidStage = 0 // 早期
	AuctionBidStageMid   AuctionBidStage = 1 // 中期
	AuctionBidStageLate  AuctionBidStage = 2 // 后期
)

// IsValid 检查拍卖阶段是否有效
func (a AuctionBidStage) IsValid() bool {
	switch a {
	case
		AuctionBidStageEarly,
		AuctionBidStageMid,
		AuctionBidStageLate:
		return true
	}
	return false
}

// AuctionBidStagV2 拍卖阶段
type AuctionBidStagV2 int64

// AuctionBidStagV2 拍卖阶段
const (
	AuctionBidStageV2Launchpad AuctionBidStagV2 = 0 // 发射台阶段
	AuctionBidStageV2Headstart AuctionBidStagV2 = 1 // 先发制人阶段
	AuctionBidStageV2Early     AuctionBidStagV2 = 2 // 早期
	AuctionBidStageV2Mid       AuctionBidStagV2 = 3 // 中期
	AuctionBidStageV2Late      AuctionBidStagV2 = 4 // 后期
)

// IsValid 检查拍卖阶段是否有效
func (a AuctionBidStagV2) IsValid() bool {
	switch a {
	case
		AuctionBidStageV2Launchpad,
		AuctionBidStageV2Headstart,
		AuctionBidStageV2Early,
		AuctionBidStageV2Mid,
		AuctionBidStageV2Late:
		return true
	}
	return false
}
