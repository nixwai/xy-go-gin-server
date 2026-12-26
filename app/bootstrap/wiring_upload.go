package bootstrap

import "github.com/nixwai/xy-go-gin-server/app/module/upload"

func uploadDependencies(deps *Deps) upload.Dependencies {
	return upload.Dependencies{
		Options: upload.Options{
			Quality:       deps.Config.Image.Quality,
			MaxWidth:      deps.Config.Image.MaxWidth,
			MaxHeight:     deps.Config.Image.MaxHeight,
			MaxFileSize:   deps.Config.Image.MaxFileSize,
			MaxFiles:      deps.Config.Image.MaxFiles,
			PublicBaseURL: deps.Config.OSS.PublicBaseURL,
			OSSRegion:     deps.Config.OSS.Region,
			OSSBucket:     deps.Config.OSS.Bucket,
		},
		Environment: deps.Config.App.Environment,
		OSS: upload.OSSConfig{
			Region:          deps.Config.OSS.Region,
			Bucket:          deps.Config.OSS.Bucket,
			AccessKeyID:     deps.Config.OSS.AccessKeyID,
			AccessKeySecret: deps.Config.OSS.AccessKeySecret,
			PublicBaseURL:   deps.Config.OSS.PublicBaseURL,
		},
	}
}
