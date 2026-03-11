package types

// AdminVersionListRequest admin Version list request
type AdminVersionListRequest struct {
	Page     int64  `json:"page" form:"page"`           // 页码
	PageSize int64  `json:"page_size" form:"page_size"` // 每页数量
	Keyword  string `json:"keyword" form:"keyword"`     // 关键词搜索
	Skip     *bool  `json:"skip" form:"skip"`           // 是否跳过
	Publish  *bool  `json:"publish" form:"publish"`     // 是否发布
	Invalid  *bool  `json:"invalid" form:"invalid"`     // 是否失效
	Internal *bool  `json:"internal" form:"internal"`   // 是否为内部版本
}

// AdminVersionListResponse admin Version list response
type AdminVersionListResponse struct {
	Total int64      `json:"total"` // 总数
	Items []*Version `json:"items"` // 列表
}

// AdminVersionCreateRequest admin Version create request
type AdminVersionCreateRequest struct {
	Version  string `json:"version" binding:"required"` // 版本号，如 1.0.0
	Build    int64  `json:"build" binding:"required"`   // 构建号，如 100
	Skip     bool   `json:"skip"`                       // 跳过版本不会提示用户更新
	Publish  bool   `json:"publish"`                    // 发布版本才会提示用户更新
	Invalid  bool   `json:"invalid"`                    // 失效版本不再使用
	Internal bool   `json:"internal"`                   // 内部版本不对外发布 并且会忽略build
}

// AdminVersionCreateResponse admin Version create response
type AdminVersionCreateResponse struct {
}

// AdminVersionUpdateRequest admin Version update request
type AdminVersionUpdateRequest struct {
	ID       int64   `json:"id" binding:"required"` // 版本ID
	Version  *string `json:"version"`               // 版本号，如 1.0.0
	Build    *int64  `json:"build"`                 // 构建号，如 100
	Skip     *bool   `json:"skip"`                  // 跳过版本不会提示用户更新
	Publish  *bool   `json:"publish"`               // 发布版本才会提示用户更新
	Invalid  *bool   `json:"invalid"`               // 失效版本不再使用
	Internal *bool   `json:"internal"`              // 内部版本不对外发布 并且会忽略build
}

// AdminVersionUpdateResponse admin Version update response
type AdminVersionUpdateResponse struct {
}

// AdminVersionDeleteRequest admin Version delete request
type AdminVersionDeleteRequest struct {
	Ids []int64 `json:"ids" binding:"required"` // 版本ID列表
}

// AdminVersionDeleteResponse admin Version delete response
type AdminVersionDeleteResponse struct {
}
