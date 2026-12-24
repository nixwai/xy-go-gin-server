//go:build !libvips || !cgo

package upload

import "context"

type unavailableProcessor struct{}

func newImageProcessor() ImageProcessor { return unavailableProcessor{} }

func (unavailableProcessor) Process(context.Context, File, ProcessOptions) (ProcessedImage, error) {
	return ProcessedImage{}, ErrLibvipsUnavailable
}

// ShutdownLibvips releases the optional image processor runtime.
func ShutdownLibvips() {}
