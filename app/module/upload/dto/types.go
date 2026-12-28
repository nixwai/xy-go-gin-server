package dto

import "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"

// PublicImage 是不含内部存储键的公开上传响应。
type PublicImage struct {
	URL      string `json:"url"`
	Category string `json:"category"`
	MIMEType string `json:"mimeType"`
	Size     int64  `json:"size"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// PublicBatchResult 是公开批量上传响应。
type PublicBatchResult struct {
	Success      []PublicImage                 `json:"success"`
	Failed       []contract.BatchUploadFailure `json:"failed"`
	TotalCount   int                           `json:"totalCount"`
	SuccessCount int                           `json:"successCount"`
}
