package types

// Version 版本信息
type Version struct {
	ID        int64  `json:"id"`         // ID
	Version   string `json:"version"`    // 版本号，如 1.0.0
	Build     int64  `json:"build"`      // 构建号，如 100
	Skip      bool   `json:"skip"`       // 跳过版本不会提示用户更新
	Publish   bool   `json:"publish"`    // 发布版本才会提示用户更新
	Invalid   bool   `json:"invalid"`    // 失效版本不再使用
	Internal  bool   `json:"internal"`   // 内部版本不对外发布
	CreatedAt int64  `json:"created_at"` // 创建时间
}
