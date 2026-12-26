package dto

import "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"

// PublicImage is the public upload response without an internal storage key.
type PublicImage struct {
	URL      string `json:"url"`
	Category string `json:"category"`
	MIMEType string `json:"mimeType"`
	Size     int64  `json:"size"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// PublicBatchResult is the public batch upload response.
type PublicBatchResult struct {
	Success      []PublicImage                 `json:"success"`
	Failed       []contract.BatchUploadFailure `json:"failed"`
	TotalCount   int                           `json:"totalCount"`
	SuccessCount int                           `json:"successCount"`
}
