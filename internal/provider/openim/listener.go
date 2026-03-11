package openim

import "fmt"

var _ OnConnListener = &DefaultOnConnListener{}

type OnConnListener interface {
	OnConnecting()
	OnConnectSuccess()
	OnConnectFailed(errCode int32, errMsg string)
	OnKickedOffline()
	OnUserTokenExpired()
	OnUserTokenInvalid(errMsg string)
}

// DefaultOnConnListener 默认连接监听器实现
type DefaultOnConnListener struct{}

// NewDefaultOnConnListener 创建默认监听器实例
func NewDefaultOnConnListener() *DefaultOnConnListener {
	return &DefaultOnConnListener{}
}

// OnConnecting 正在连接
func (l *DefaultOnConnListener) OnConnecting() {
	fmt.Println("[OpenIM] OnConnecting: 正在连接中...")
}

// OnConnectSuccess 连接成功
func (l *DefaultOnConnListener) OnConnectSuccess() {
	fmt.Println("[OpenIM] OnConnectSuccess: 连接成功")
}

// OnConnectFailed 连接失败
func (l *DefaultOnConnListener) OnConnectFailed(errCode int32, errMsg string) {
	fmt.Printf("[OpenIM] OnConnectFailed: 连接失败 - 错误码: %d, 错误信息: %s\n", errCode, errMsg)
}

// OnKickedOffline 被踢下线
func (l *DefaultOnConnListener) OnKickedOffline() {
	fmt.Println("[OpenIM] OnKickedOffline: 用户被踢下线")
}

// OnUserTokenExpired 用户令牌过期
func (l *DefaultOnConnListener) OnUserTokenExpired() {
	fmt.Println("[OpenIM] OnUserTokenExpired: 用户令牌已过期")
}

// OnUserTokenInvalid 用户令牌无效
func (l *DefaultOnConnListener) OnUserTokenInvalid(errMsg string) {
	fmt.Printf("[OpenIM] OnUserTokenInvalid: 用户令牌无效 - %s\n", errMsg)
}
