package types

// BombActivity 炸弹活动
type BombActivity struct {
	ID              int64    `json:"id"`               // ID
	Name            string   `json:"name"`             // 活动名称
	Enabled         bool     `json:"enabled"`          // 是否启用
	UserIds         []string `json:"user_ids"`         // 用户ID列表
	Total           int64    `json:"total"`            // 每次送的数量
	Amount          int64    `json:"amount"`           // 每个炸弹的金额
	Limit           int64    `json:"limit"`            // 每个用户每天领取次数限制 0表示不限制
	Period          string   `json:"period"`           // 可填crontab格式，也可以填IntervalSeconds 二选一
	StartAt         int64    `json:"start_at"`         // 活动开始时间 单位秒级时间戳
	EndAt           int64    `json:"end_at"`           // 活动结束时间 单位秒级时间戳
	IntervalSeconds int64    `json:"interval_seconds"` // 间隔秒数，根据Period是纯数字时计算得出
}

// BombActivityRequest 炸弹活动请求
type BombActivityRequest struct {
	ID int64 `json:"id" form:"id"`
}

// BombActivityListRequest 炸弹活动列表请求
type BombActivityListRequest struct {
	Page     int64     `json:"page" form:"page"`
	PageSize int64     `json:"page_size" form:"page_size"`
	Keyword  string    `json:"keyword" form:"keyword"`
	Ids      *[]string `json:"ids" form:"ids"` // id 列表
}

// BombActivityListResponse 炸弹活动列表响应
type BombActivityListResponse struct {
	Total int64           `json:"total"`
	Items []*BombActivity `json:"items"`
}

// BombActivityCreateRequest 炸弹活动创建请求
type BombActivityCreateRequest struct {
	Name    string   `json:"name" binding:"required"`     // 活动名称
	Enabled bool     `json:"enabled"`                     // 是否启用
	UserIds []string `json:"user_ids"`                    // 用户ID列表
	Total   int64    `json:"total" binding:"required"`    // 每次送的数量 默认3
	Amount  int64    `json:"amount" binding:"required"`   // 每个炸弹的金额
	Limit   int64    `json:"limit" binding:"required"`    // 每个炸弹允许多少人领取 默认1
	Period  string   `json:"period" binding:"required"`   // 可填crontab格式，也可以填IntervalSeconds 二选一
	StartAt int64    `json:"start_at" binding:"required"` // 活动开始时间 单位秒级时间戳
	EndAt   int64    `json:"end_at" binding:"required"`   // 活动结束时间 单位秒级时间戳
}

// BombActivityDeleteRequest 炸弹活动删除请求
type BombActivityDeleteRequest struct {
	Ids []int64 `json:"ids"`
}

// BombActivityUpdateRequest 炸弹活动更新请求
type BombActivityUpdateRequest struct {
	Name            *string   `json:"name"`             // 活动名称
	Enabled         *bool     `json:"enabled"`          // 是否启用
	UserIds         *[]string `json:"user_ids"`         // 用户ID列表
	Total           *int64    `json:"total"`            // 每次送的数量 默认3
	Amount          *int64    `json:"amount"`           // 每个炸弹的金额
	Limit           *int64    `json:"limit"`            // 每个用户每天领取次数限制 默认1
	Period          *string   `json:"period"`           // 可填crontab格式，也可以填IntervalSeconds 二选一
	StartAt         *int64    `json:"start_at"`         // 活动开始时间 单位秒级时间戳
	EndAt           *int64    `json:"end_at"`           // 活动结束时间 单位秒级时间戳
	IntervalSeconds *int64    `json:"interval_seconds"` // 间隔秒数，根据Period是纯数字时计算得出
}

// BombActivityUpdateResponse 炸弹活动更新响应
type BombActivityUpdateResponse struct {
}
