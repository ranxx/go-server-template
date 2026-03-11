package config

import (
	"io"
	"os"
	"strings"

	"github.com/ranxx/go-server-template/internal/constants"
	"gopkg.in/yaml.v3"
)

var conf *Config = new(Config)

// Config 配置
type Config struct {
	Addr      string    `json:"addr" yaml:"addr"`
	Game      Game      `json:"game" yaml:"game"`
	Jwt       Jwt       `json:"jwt" yaml:"jwt"`
	Mysql     Mysql     `json:"mysql" yaml:"mysql"`
	Redis     Redis     `json:"redis" yaml:"redis"`
	Docs      Docs      `json:"docs" yaml:"docs"`
	Static    Static    `json:"static" yaml:"static"`
	Apple     Apple     `json:"apple" yaml:"apple"`
	OpenIM    OpenIM    `json:"openim" yaml:"openim"`
	Ethereum  Ethereum  `json:"ethereum" yaml:"ethereum"`
	Tokens    []Tokens  `json:"tokens" yaml:"tokens"`
	S3        S3        `json:"s3" yaml:"s3"`
	Bomb      Bomb      `json:"bomb" yaml:"bomb"`
	BombRunny BombRunny `json:"bomb_runny" yaml:"bomb_runny"`
}

// BombRunny bomb runny
type BombRunny struct {
	Round1DurationMin     int64 `json:"round1_duration_min" yaml:"round1_duration_min"`           // 第一轮最短持续时间，单位秒
	Round1DurationMax     int64 `json:"round1_duration_max" yaml:"round1_duration_max"`           // 第一轮最长持续时间，单位秒
	Round2DurationMin     int64 `json:"round2_duration_min" yaml:"round2_duration_min"`           // 第二轮最短持续时间，单位秒
	Round2DurationMax     int64 `json:"round2_duration_max" yaml:"round2_duration_max"`           // 第二轮最长持续时间，单位秒
	BombTrajectoryTimeMin int64 `json:"bomb_trajectory_time_min" yaml:"bomb_trajectory_time_min"` // 炸弹轨迹最短时间，单位毫秒
	BombTrajectoryTimeMax int64 `json:"bomb_trajectory_time_max" yaml:"bomb_trajectory_time_max"` // 炸弹轨迹最长时间，单位毫秒
	BotReactionTimeMin    int64 `json:"bot_reaction_time_min" yaml:"bot_reaction_time_min"`       // 机器人反应最短时间，单位毫秒
	BotReactionTimeMax    int64 `json:"bot_reaction_time_max" yaml:"bot_reaction_time_max"`       // 机器人反应最长时间，单位毫秒
}

// Bomb bomb
type Bomb struct {
	ShareHost string `json:"share_host" yaml:"share_host"` // 炸弹分享链接域名
}

// S3 s3
type S3 struct {
	AvatarURL       string `json:"avatar_url" yaml:"avatar_url"`               // Avatar base url
	BombURL         string `json:"bomb_url" yaml:"bomb_url"`                   // Bomb base url
	BombKey         string `json:"bomb_key" yaml:"bomb_key"`                   // Bomb base key
	Endpoint        string `json:"endpoint" yaml:"endpoint"`                   // Storage endpoint for S3
	Region          string `json:"region" yaml:"region"`                       // Storage region for S3
	Bucket          string `json:"bucket" yaml:"bucket"`                       // Storage bucket name
	AccessKeyID     string `json:"access_key_id" yaml:"access_key_id"`         // Storage Access Key ID
	SecretAccessKey string `json:"secret_access_key" yaml:"secret_access_key"` // Storage Secret Access Key
}

// Tokens tokens
type Tokens struct {
	ChainType       constants.ChainType `json:"chain_type" yaml:"chain_type"`             // 链类型
	Symbol          constants.CoinType  `json:"symbol" yaml:"symbol"`                     // 币种类型
	Address         string              `json:"address" yaml:"address"`                   // 代币合约地址
	Admin           string              `json:"admin" yaml:"admin"`                       // 管理员地址
	Decimals        int                 `json:"decimals" yaml:"decimals"`                 // 小数位数
	Airdrop         int64               `json:"airdrop" yaml:"airdrop"`                   // 空投数量（原始值）
	AirdropInterval int64               `json:"airdrop_interval" yaml:"airdrop_interval"` // 空投间隔，单位秒
}

// Megaeth megaeth
type Megaeth struct {
	Enable         bool   `json:"enable" yaml:"enable"`                   // 是否启用
	RPCURL         string `json:"rpc_url" yaml:"rpc_url"`                 // RPC 节点地址
	PrivateKey     string `json:"private_key" yaml:"private_key"`         // 私钥（不带 0x 前缀）
	TokenAddress   string `json:"token_address" yaml:"token_address"`     // SocialToken 合约地址
	ManagerAddress string `json:"manager_address" yaml:"manager_address"` // BalanceManager 合约地址
	USDMAddress    string `json:"usdm_address" yaml:"usdm_address"`       // MegaethUsdm 合约地址
	Admin          string `json:"admin" yaml:"admin"`                     // 管理员地址
	ChainID        int64  `json:"chain_id" yaml:"chain_id"`               // 链 ID
}

// Ethereum ethereum
type Ethereum struct {
	Enable bool   `json:"enable" yaml:"enable"`   // 是否启用
	RPCURL string `json:"rpc_url" yaml:"rpc_url"` // RPC 节点地址
}

// Timberman 伐木工
type Timberman struct {
	ReactionsTimeMin   int `json:"reactions_time_min" yaml:"reactions_time_min"`
	ReactionsTimeMax   int `json:"reactions_time_max" yaml:"reactions_time_max"`
	MistakeProbability int `json:"mistake_probability" yaml:"mistake_probability"`
}

// Game 游戏相关配置
type Game struct {
	Address   string    `json:"address" yaml:"address"`
	Timberman Timberman `json:"timberman" yaml:"timberman"`
	Score     int64     `json:"score" yaml:"score"` // 玩游戏获得的积分
}

// OpenIM openim
type OpenIM struct {
	AppID     string `json:"app_id" yaml:"app_id"`
	UserID    string `json:"user_id" yaml:"user_id"`
	APIAddr   string `json:"api_addr" yaml:"api_addr"`
	Websocket string `json:"websocket" yaml:"websocket"`
}

// Apple apple push notifications
type Apple struct {
	P8Key           string `json:"p8_key" yaml:"p8_key"`
	KeyID           string `json:"key_id" yaml:"key_id"`
	TeamID          string `json:"team_id" yaml:"team_id"`
	BundleID        string `json:"bundle_id" yaml:"bundle_id"`
	TestFlightURL   string `json:"testflight_url" yaml:"testflight_url"`       // TestFlight 测试链接
	TestFlightURLVc string `json:"testflight_url_vc" yaml:"testflight_url_vc"` // TestFlight 测试链接
}

// Static static
type Static struct {
	Dir  string `json:"dir" yaml:"dir"`
	Host string `json:"host" yaml:"host"`
}

// Jwt jwt
type Jwt struct {
	Token   string `json:"token" yaml:"token"`
	Expired int64  `json:"expired" yaml:"expired"`
}

// Mysql ...
type Mysql struct {
	Dsn string `json:"dsn" yaml:"dsn"`
}

// Redis ...
type Redis struct {
	Host string `json:"host" yaml:"host"`
	Pwd  string `json:"pwd" yaml:"pwd"`
	DB   int    `json:"db" yaml:"db"`
	TLS  bool   `json:"tls" yaml:"tls"`
}

// Docs docs
type Docs struct {
	Host string `json:"host" yaml:"host"`
}

// GetTokenByChainType get token by chain type
func (c *Config) GetTokenByChainType(chainType constants.ChainType) *Tokens {
	for _, v := range c.Tokens {
		if strings.EqualFold(string(v.ChainType), string(chainType)) {
			return &v
		}
	}
	return nil
}

// GetTokenByChainTypeAndCoin get token by chain type and coin type
func (c *Config) GetTokenByChainTypeAndCoin(chainType constants.ChainType, coin constants.CoinType) *Tokens {
	for _, v := range c.Tokens {
		if strings.EqualFold(string(v.ChainType), string(chainType)) && strings.EqualFold(string(v.Symbol), string(coin)) {
			return &v
		}
	}
	return nil
}

// GetConfig ...
func GetConfig() *Config {
	return conf
}

// GetLogio ...
func GetLogio() io.Writer {
	return os.Stdout
}

// Init ...
func Init(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if err = yaml.Unmarshal(data, conf); err != nil {
		panic(err)
	}
}
