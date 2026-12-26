package bootstrap

import (
	"fmt"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/module/upload"
)

func newUploadService(deps *Deps) (*upload.Service, error) {
	options := upload.Options{Quality: deps.Config.Image.Quality, MaxWidth: deps.Config.Image.MaxWidth, MaxHeight: deps.Config.Image.MaxHeight, MaxFileSize: deps.Config.Image.MaxFileSize, MaxFiles: deps.Config.Image.MaxFiles, PublicBaseURL: deps.Config.OSS.PublicBaseURL, OSSRegion: deps.Config.OSS.Region, OSSBucket: deps.Config.OSS.Bucket}
	if deps.Config.App.Environment == "test" {
		return upload.NewService(options, upload.NewMemoryStorage(), nil)
	}
	if strings.TrimSpace(deps.Config.OSS.Region) != "" && strings.TrimSpace(deps.Config.OSS.Bucket) != "" && strings.TrimSpace(deps.Config.OSS.AccessKeyID) != "" && strings.TrimSpace(deps.Config.OSS.AccessKeySecret) != "" {
		storage, err := upload.NewAliOSSStorage(upload.OSSConfig{Region: deps.Config.OSS.Region, Bucket: deps.Config.OSS.Bucket, AccessKeyID: deps.Config.OSS.AccessKeyID, AccessKeySecret: deps.Config.OSS.AccessKeySecret, PublicBaseURL: deps.Config.OSS.PublicBaseURL})
		if err != nil {
			return nil, fmt.Errorf("configure OSS storage: %w", err)
		}
		return upload.NewService(options, storage, nil)
	}
	if deps.Config.App.Environment != "development" {
		return nil, fmt.Errorf("production upload storage requires complete OSS configuration")
	}
	storage, err := upload.NewLocalStorage(upload.DefaultLocalStorageDir)
	if err != nil {
		return nil, fmt.Errorf("configure local upload storage: %w", err)
	}
	if strings.TrimSpace(options.PublicBaseURL) == "" {
		options.PublicBaseURL = "/"
	}
	return upload.NewService(options, storage, nil)
}
