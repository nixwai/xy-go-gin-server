//go:build !libvips || !cgo

package processor

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

type unavailableProcessor struct{}

// New returns the unavailable processor when libvips is not built.
func New() contract.ImageProcessor { return unavailableProcessor{} }

func (unavailableProcessor) Process(context.Context, contract.File, contract.ProcessOptions) (contract.ProcessedImage, error) {
	return contract.ProcessedImage{}, contract.ErrLibvipsUnavailable
}

// ShutdownLibvips releases the optional image processor runtime.
func ShutdownLibvips() {}
