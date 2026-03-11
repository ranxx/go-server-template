package constants

// constants
const (
	RedisKeyUserRegisterLock     = "user:register:lock."
	RedisKeyUserCardAddLock      = "user:card:add:lock."
	RedisKeyUserInviteLock       = "user:invite:lock."
	RedisKeyOpenIMToken          = "openim:token"
	RedisKeyMegaethBlock         = "megaeth:block"
	RedisKeyBlockTransaction     = "block:transaction."
	RedisKeyScratchLotteryLock   = "scratch:lottery:lock:"
	RedisKeyScratchLotteryUser   = "scratch:lottery:user:"
	RedisKeyUserBalanceLock      = "user:balance:lock."
	RedisKeyUserDepositLock      = "user:deposit:lock."
	RedisKeyUserAirdropLock      = "user:airdrop:lock."
	RedisKeyUserBidTicketLock    = "user:bidticket:lock."
	RedisKeyUserTransferLock     = "user:transfer:lock."
	RedisKeyInvitationConfig     = "invitation:config"
	RedisKeyAuctionScanBidAtLock = "auction:scan:bidat:lock."
	RedisKeyBombGrabLock         = "bomb:grab:lock."
)
