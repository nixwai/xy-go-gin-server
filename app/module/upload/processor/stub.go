//go:build !libvips || !cgo

package processor

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

type unavailableProcessor struct{}

// New 在未启用 libvips 或 CGO 时返回不可用处理器。
func New() contract.ImageProcessor { return unavailableProcessor{} }

func (unavailableProcessor) Process(context.Context, contract.File, contract.ProcessOptions) (contract.ProcessedImage, error) {
	return contract.ProcessedImage{}, contract.ErrLibvipsUnavailable
}

// ShutdownLibvips 在未启用 libvips 或 CGO 时为空操作。
func ShutdownLibvips() {}
