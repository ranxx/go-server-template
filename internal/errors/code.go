package errors

//go:generate go run ../../cmd/gen-err-msg/main.go

// err code
const (
	// common 900
	ErrDbError                 ErrNumber = 90001 // 数据库异常
	ErrNotFound                ErrNumber = 90002 // 不存在
	ErrMustLogin               ErrNumber = 90003 // 必须登录
	ErrTokenInvalid            ErrNumber = 90004 // token 无效
	ErrTokenExpired            ErrNumber = 90005 // token 过期
	ErrServiceUnavailable      ErrNumber = 90006 // 服务不可用
	ErrServiceMaintenance      ErrNumber = 90007 // 服务维护中
	ErrBadRequest              ErrNumber = 90008 // 参数有误
	ErrInternalError           ErrNumber = 90009 // 服务器异常
	ErrUnsupportAction         ErrNumber = 90010 // 不支持的操作
	ErrMessageOrderIsIncorrect ErrNumber = 90011 // 消息顺序有误
	ErrPermissionDenied        ErrNumber = 90012 // 没有权限
	ErrFrequentRequests        ErrNumber = 90013 // 请求频繁
	ErrPayPwdIncorrect         ErrNumber = 90014 // 支付密码错误
	ErrOldPayPwdIncorrect      ErrNumber = 90015 // 旧支付密码错误
	ErrWebSocketHandshake      ErrNumber = 90016 // WebSocket 握手
	ErrUserPermissionDenied    ErrNumber = 90017 // 用户权限不足
	ErrIPStateNotAllowed       ErrNumber = 90018 // 当前 IP 归属地由于州限制不允许访问

	// user 901
	ErrUserNotFound            ErrNumber = 90101 // 用户不存在
	ErrEmailRegistered         ErrNumber = 90102 // 邮箱已注册
	ErrMobileRegistered        ErrNumber = 90103 // 手机号已注册
	ErrMobileInvalid           ErrNumber = 90104 // 手机号无效
	ErrUserOrPwd               ErrNumber = 90105 // 用户或密码错误
	ErrVerificationCodeInvalid ErrNumber = 90106 // 验证码无效

	// websocket 902 - WebSocket连接相关错误
	ErrWSConnectionClosed      ErrNumber = 90201 // WebSocket连接已关闭
	ErrWSConnectionNotFound    ErrNumber = 90202 // WebSocket连接不存在
	ErrWSSendChannelFull       ErrNumber = 90203 // WebSocket发送通道已满
	ErrWSInvalidConnection     ErrNumber = 90204 // 无效的WebSocket连接
	ErrWSMaxConnectionsReached ErrNumber = 90205 // 已达到最大连接数
	ErrWSManagerNotStarted     ErrNumber = 90206 // 连接管理器未启动
	ErrWSManagerAlreadyStarted ErrNumber = 90207 // 连接管理器已启动
	ErrWSServerNotRunning      ErrNumber = 90208 // WebSocket服务器未运行
	ErrWSServerAlreadyRunning  ErrNumber = 90209 // WebSocket服务器已运行
	ErrWSInvalidUpgrade        ErrNumber = 90210 // 无效的WebSocket升级
	ErrWSInvalidMessageType    ErrNumber = 90211 // 无效的消息类型
	ErrWSMessageTooLarge       ErrNumber = 90212 // 消息过大
	ErrWSInvalidMessageData    ErrNumber = 90213 // 无效的消息数据

	// room 903 - 房间相关错误
	ErrRoomNotFound      ErrNumber = 90301 // 房间不存在
	ErrRoomAlreadyExists ErrNumber = 90302 // 房间已存在
	ErrRoomClosed        ErrNumber = 90303 // 房间已关闭
	ErrMaxRoomsReached   ErrNumber = 90304 // 已达到最大房间数
	ErrUserNotInRoom     ErrNumber = 90305 // 用户不在房间中
	ErrRoomFull          ErrNumber = 90306 // 房间已满
	ErrRoomAlreadyEnded  ErrNumber = 90307 // 房间已结算
	ErrRoomInGame        ErrNumber = 90308 // 房间游戏中

	// game 904 - 游戏相关错误
	ErrGameNotStarted     ErrNumber = 90401 // 游戏未开始
	ErrGameAlreadyStarted ErrNumber = 90402 // 游戏已开始
	ErrGameFinished       ErrNumber = 90403 // 游戏已结束
	ErrInvalidGameAction  ErrNumber = 90404 // 无效的游戏动作
	ErrNotEnoughPlayers   ErrNumber = 90405 // 玩家数量不足
	ErrTooManyPlayers     ErrNumber = 90406 // 玩家数量过多
	ErrPlayerNotReady     ErrNumber = 90407 // 玩家未准备

	// game_history 908 - 游戏历史记录相关错误
	ErrGameHistoryNotFound ErrNumber = 90801 // 游戏历史记录不存在

	// invite 909 - 邀请相关错误
	ErrInviteNotFound        ErrNumber = 90901 // 邀请不存在
	ErrInviteVersionConflict ErrNumber = 90902 // 邀请版本冲突
	ErrInviteCodeExists      ErrNumber = 90903 // 邀请码已存在
	ErrInviteExpired         ErrNumber = 90904 // 邀请已过期
	ErrInviteUsed            ErrNumber = 90905 // 邀请已使用
	ErrInviteInvalid         ErrNumber = 90906 // 邀请无效
	ErrSelfInvite            ErrNumber = 90907 // 不能邀请自己
	ErrAlreadyInvited        ErrNumber = 90908 // 已经邀请过该用户

	// wallet 910 - 钱包相关错误
	ErrWalletNotFound      ErrNumber = 91001 // 钱包不存在
	ErrWalletAlreadyExists ErrNumber = 91002 // 钱包已存在
	ErrVersionMismatch     ErrNumber = 91003 // 版本冲突
	ErrChainNotSupported   ErrNumber = 91004 // 链不支持
	ErrInsufficientBalance ErrNumber = 91005 // 余额不足

	// balance_history 911 - 余额历史相关错误
	ErrBalanceHistoryNotFound ErrNumber = 91101 // 余额历史记录不存在

	// bomb 916 - 炸弹相关错误
	ErrBombNotFound            ErrNumber = 91601 // 炸弹不存在
	ErrBombGrabNotFound        ErrNumber = 91602 // 抢炸弹记录不存在
	ErrBombAlreadyGrabbed      ErrNumber = 91603 // 已经抢过该炸弹
	ErrBombEmpty               ErrNumber = 91604 // 炸弹已抢完
	ErrGameAlreadySubmitted    ErrNumber = 91605 // 游戏结果已提交
	ErrBombCannotGrabOwn       ErrNumber = 91606 // 不能抢自己的炸弹
	ErrBombActivityNewUserOnly ErrNumber = 91607 // 该炸弹仅限新用户抢

	// version 917 - 版本控制相关错误
	ErrVersionNotFound ErrNumber = 91701 // 版本不存在
	ErrVersionExists   ErrNumber = 91702 // 版本已存在
	ErrVersionInvalid  ErrNumber = 91703 // 版本无效
	ErrVersionUpdate   ErrNumber = 91704 // 需要更新版本

	// items_history 918 - 道具历史相关错误
	ErrItemsHistoryNotFound ErrNumber = 91801 // 道具历史记录不存在
)
