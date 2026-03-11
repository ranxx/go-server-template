package types

// StorageUploadRequest upload request
type StorageUploadRequest struct {
}

// StorageUploadResponse upload response
type StorageUploadResponse struct {
	URL string `json:"url"` // 文件访问 URL
}
