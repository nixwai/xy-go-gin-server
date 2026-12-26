//go:build libvips && cgo

package processor

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/davidbyttow/govips/v2/vips"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

type libvipsProcessor struct{}

var (
	libvipsStartOnce sync.Once
	libvipsStartErr  error
)

// New returns the libvips-backed image processor.
func New() contract.ImageProcessor { return libvipsProcessor{} }

func ensureLibvips() error {
	libvipsStartOnce.Do(func() {
		libvipsStartErr = vips.Startup(&vips.Config{
			ConcurrencyLevel:       1,
			MaxCacheFiles: 0,
			MaxCacheMem:            contract.DefaultMemoryBudget,
			MaxCacheSize:           100,
		})
	})
	return libvipsStartErr
}

// ShutdownLibvips releases the optional image processor runtime.
func ShutdownLibvips() {
	if libvipsStartErr == nil {
		vips.Shutdown()
	}
}

func (libvipsProcessor) Process(ctx context.Context, file contract.File, options contract.ProcessOptions) (contract.ProcessedImage, error) {
	if err := ctx.Err(); err != nil {
		return contract.ProcessedImage{}, err
	}
	if err := ensureLibvips(); err != nil {
		return contract.ProcessedImage{}, err
	}

	expected, ok := inputType(file.MIMEType)
	if !ok {
		return contract.ProcessedImage{}, fmt.Errorf("unsupported image MIME type %q", file.MIMEType)
	}
	actual := vips.DetermineImageType(file.Buffer)
	if actual == vips.ImageTypeUnknown {
		return contract.ProcessedImage{}, fmt.Errorf("decode image: invalid image")
	}
	if actual == vips.ImageTypeGIF && !options.AllowGIF {
		return contract.ProcessedImage{}, fmt.Errorf("GIF images are not allowed")
	}
	if actual != expected {
		return contract.ProcessedImage{}, fmt.Errorf("image format does not match MIME type")
	}

	params := vips.NewImportParams()
	if actual == vips.ImageTypeGIF {
		params.NumPages.Set(-1)
	}
	image, err := vips.LoadImageFromBuffer(file.Buffer, params)
	if err != nil {
		return contract.ProcessedImage{}, fmt.Errorf("decode image: %w", err)
	}
	defer image.Close()

	if actual == vips.ImageTypeGIF {
		if err := checkGIFPixels(image, options.GIFInputPixels); err != nil {
			return contract.ProcessedImage{}, err
		}
	}

	pageHeight := image.PageHeight()
	if pageHeight <= 0 {
		pageHeight = image.Height()
	}
	scale := resizeScale(image.Width(), pageHeight, options.MaxWidth, options.MaxHeight)
	if scale < 1 {
		if err := image.Resize(scale, vips.KernelLanczos3); err != nil {
			return contract.ProcessedImage{}, fmt.Errorf("resize image: %w", err)
		}
	}

	output, mimeType, extension, err := exportImage(image, file.MIMEType, options.Quality)
	if err != nil {
		return contract.ProcessedImage{}, fmt.Errorf("encode image: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return contract.ProcessedImage{}, err
	}

	width := image.Width()
	height := image.PageHeight()
	if height <= 0 {
		height = image.Height()
	}
	return contract.ProcessedImage{
		Buffer:    output,
		MIMEType:  mimeType,
		Extension: extension,
		Width:     width,
		Height:    height,
	}, nil
}

func inputType(mimeType string) (vips.ImageType, bool) {
	switch mimeType {
	case "image/jpeg":
		return vips.ImageTypeJPEG, true
	case "image/png":
		return vips.ImageTypePNG, true
	case "image/webp":
		return vips.ImageTypeWEBP, true
	case "image/avif":
		return vips.ImageTypeAVIF, true
	case "image/tiff":
		return vips.ImageTypeTIFF, true
	case "image/gif":
		return vips.ImageTypeGIF, true
	default:
		return vips.ImageTypeUnknown, false
	}
}

func checkGIFPixels(image *vips.ImageRef, limit int64) error {
	if limit <= 0 {
		return nil
	}
	pages := image.Pages()
	if pages < 1 {
		pages = 1
	}
	pageHeight := image.PageHeight()
	if pageHeight <= 0 {
		pageHeight = image.Height()
	}
	pixels := int64(image.Width()) * int64(pageHeight) * int64(pages)
	if pixels > limit {
		return fmt.Errorf("GIF input pixels exceed the limit")
	}
	return nil
}

func resizeScale(width, height, maxWidth, maxHeight int) float64 {
	if width <= 0 || height <= 0 || maxWidth <= 0 || maxHeight <= 0 {
		return 1
	}
	scale := math.Min(float64(maxWidth)/float64(width), float64(maxHeight)/float64(height))
	if scale > 1 {
		return 1
	}
	return scale
}

func exportImage(image *vips.ImageRef, inputMIME string, quality int) ([]byte, string, string, error) {
	switch inputMIME {
	case "image/jpeg":
		params := vips.NewJpegExportParams()
		params.Quality = quality
		params.StripMetadata = true
		data, _, err := image.ExportJpeg(params)
		return data, "image/jpeg", "jpg", err
	case "image/png":
		params := vips.NewPngExportParams()
		params.Quality = quality
		params.StripMetadata = true
		data, _, err := image.ExportPng(params)
		return data, "image/png", "png", err
	case "image/webp":
		params := vips.NewWebpExportParams()
		params.Quality = quality
		params.StripMetadata = true
		data, _, err := image.ExportWebp(params)
		return data, "image/webp", "webp", err
	case "image/gif":
		params := vips.NewGifExportParams()
		params.StripMetadata = true
		data, _, err := image.ExportGIF(params)
		return data, "image/gif", "gif", err
	case "image/avif", "image/tiff":
		params := vips.NewWebpExportParams()
		params.Quality = quality
		params.StripMetadata = true
		data, _, err := image.ExportWebp(params)
		return data, "image/webp", "webp", err
	default:
		return nil, "", "", fmt.Errorf("unsupported image MIME type %q", inputMIME)
	}
}
