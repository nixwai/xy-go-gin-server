package contract

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

const (
	DefaultCategory       = "other"
	DefaultQuality        = 75
	DefaultMaxWidth       = 3840
	DefaultMaxHeight      = 2160
	DefaultMaxFileSize    = 30 * 1024 * 1024
	DefaultMaxFiles       = 50
	DefaultMemoryBudget   = 64 * 1024 * 1024
	DefaultConcurrency    = 3
	DefaultGIFInputPixels = 80_000_000
)

// ErrLibvipsUnavailable indicates that image processing requires the libvips build.
var ErrLibvipsUnavailable = errors.New("image processing is unavailable: build with libvips and cgo")

// CategoryPattern validates the upload category segment.
var CategoryPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Options configures image validation, processing, and public resource URLs.
type Options struct {
	Quality        int
	MaxWidth       int
	MaxHeight      int
	MaxFileSize    int64
	MaxFiles       int
	MemoryBudget   int64
	Concurrency    int
	GIFInputPixels int64
	PublicBaseURL  string
	OSSRegion      string
	OSSBucket      string
}

// OSSConfig contains the credentials and endpoint settings used by OSSStorage.
type OSSConfig struct {
	Region          string
	Bucket          string
	AccessKeyID     string
	AccessKeySecret string
	Endpoint        string
	PublicBaseURL   string
}

// File is an in-memory multipart file accepted by upload and article services.
type File struct {
	FieldName    string
	OriginalName string
	MIMEType     string
	Size         int64
	Buffer       []byte
}

// Image is the processed image metadata returned to business modules.
type Image struct {
	StorageKey string `json:"storageKey"`
	Category   string `json:"category"`
	MIMEType   string `json:"mimeType"`
	Size       int64  `json:"size"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
}

// StoredObject identifies an object successfully written to object storage.
type StoredObject struct {
	StorageKey string
}

// ObjectStorage stores and removes processed image objects.
type ObjectStorage interface {
	Put(context.Context, string, []byte, string) (StoredObject, error)
	Delete(context.Context, string) error
}

// ProcessOptions controls one image processing operation.
type ProcessOptions struct {
	Quality        int
	MaxWidth       int
	MaxHeight      int
	AllowGIF       bool
	GIFInputPixels int64
}

// ProcessedImage contains the encoded image and the metadata required for storage.
type ProcessedImage struct {
	Buffer    []byte
	MIMEType  string
	Extension string
	Width     int
	Height    int
}

// ImageProcessor validates, decodes, resizes, and encodes one image.
type ImageProcessor interface {
	Process(context.Context, File, ProcessOptions) (ProcessedImage, error)
}

// BatchUploadFailure describes a file that was not stored.
type BatchUploadFailure struct {
	Filename string `json:"filename"`
	Reason   string `json:"reason"`
}

// BatchUploadResult preserves input order for successful and failed files.
type BatchUploadResult struct {
	Success      []Image              `json:"success"`
	Failed       []BatchUploadFailure `json:"failed"`
	TotalCount   int                  `json:"totalCount"`
	SuccessCount int                  `json:"successCount"`
}

// CleanFilename removes path components, control characters, and excessive length.
func CleanFilename(filename string) string {
	filename = strings.NewReplacer("\\", "/").Replace(filename)
	if index := strings.LastIndexByte(filename, '/'); index >= 0 {
		filename = filename[index+1:]
	}
	filename = strings.Map(func(r rune) rune {
		if r < 32 {
			return -1
		}
		return r
	}, filename)
	runes := []rune(filename)
	if len(runes) > 255 {
		runes = runes[:255]
	}
	return string(runes)
}
