package types

// FileUploadRequest 文件上传请求
type FileUploadRequest struct {
}

// FileUploadResponse 文件分片上传请求
type FileUploadResponse struct {
	URL string `json:"url"`
}
