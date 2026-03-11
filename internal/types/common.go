package types

// CommonAvatarListRequest 头像列表请求
type CommonAvatarListRequest struct {
}

// CommonAvatarListResponse 头像列表响应
type CommonAvatarListResponse struct {
	Items []string `json:"items"`
}
