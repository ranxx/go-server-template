package tcp

import (
	"github.com/ranxx/go-server-template/internal/network"
)

func defaultOptions() network.Options {
	opts := network.Options{
		Address: ":8080",
	}
	return opts
}

// // ServerConfig 服务器配置
// type ServerConfig struct {
// 	// 监听地址，格式: "host:port"，例如: ":8080" 或 "127.0.0.1:8080"
// 	ListenAddr string
// 	// 最大连接数
// 	MaxConnections int
// 	// 读缓冲区大小
// 	ReadBufferSize int
// 	// 写缓冲区大小
// 	WriteBufferSize int
// 	// 读超时时间
// 	ReadTimeout time.Duration
// 	// 写超时时间
// 	WriteTimeout time.Duration
// 	// 消息编码器
// 	Coder Coder
// 	// TCP Keep-Alive 配置
// 	KeepAlive bool
// 	// Keep-Alive 时间间隔
// 	KeepAlivePeriod time.Duration
// }
