package contract

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

const (
	// DefaultCategory 是未指定图片分类时使用的分类。
	DefaultCategory = "other"
	// DefaultQuality 是图片编码的默认质量。
	DefaultQuality = 75
	// DefaultMaxWidth 是默认最大图片宽度（像素）。
	DefaultMaxWidth = 3840
	// DefaultMaxHeight 是默认最大图片高度（像素）。
	DefaultMaxHeight = 2160
	// DefaultMaxFileSize 是单文件默认最大字节数。
	DefaultMaxFileSize = 30 * 1024 * 1024
	// DefaultMaxFiles 是单批默认最大文件数。
	DefaultMaxFiles = 50
	// DefaultMemoryBudget 是单批图片处理的默认内存预算（字节）。
	DefaultMemoryBudget = 64 * 1024 * 1024
	// DefaultConcurrency 是默认图片处理并发度。
	DefaultConcurrency = 3
	// DefaultGIFInputPixels 是 GIF 输入默认最大像素数。
	DefaultGIFInputPixels = 80_000_000
)

// ErrLibvipsUnavailable 表示当前构建未启用 libvips 或未启用 CGO，图片处理不可用。
var ErrLibvipsUnavailable = errors.New("image processing is unavailable: build with libvips and cgo")

// CategoryPattern 校验上传分类路径段。
var CategoryPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Options 配置图片校验、处理和公开资源 URL。
type Options struct {
	// Quality 是输出图片质量，取值范围为 1 到 100。
	Quality int
	// MaxWidth 是输出图片最大宽度（像素）。
	MaxWidth int
	// MaxHeight 是输出图片最大高度（像素）。
	MaxHeight int
	// MaxFileSize 是单文件最大字节数。
	MaxFileSize int64
	// MaxFiles 是单批最大文件数。
	MaxFiles int
	// MemoryBudget 是单批处理允许占用的最大字节数。
	MemoryBudget int64
	// Concurrency 是图片处理并发数。
	Concurrency int
	// GIFInputPixels 是 GIF 输入允许的最大像素数。
	GIFInputPixels int64
	// PublicBaseURL 是生成公开图片 URL 的基础地址。
	PublicBaseURL string
	// OSSRegion 是阿里云 OSS 区域。
	OSSRegion string
	// OSSBucket 是阿里云 OSS 存储桶。
	OSSBucket string
}

// OSSConfig 保存 OSSStorage 使用的凭据和端点配置。
type OSSConfig struct {
	Region          string
	Bucket          string
	AccessKeyID     string
	AccessKeySecret string
	Endpoint        string
	PublicBaseURL   string
}

// File 是上传和文章服务接受的内存多部分文件。
type File struct {
	FieldName    string
	OriginalName string
	MIMEType     string
	Size         int64
	Buffer       []byte
}

// Image 是返回给业务模块的处理后图片元数据。
type Image struct {
	StorageKey string `json:"storageKey"`
	Category   string `json:"category"`
	MIMEType   string `json:"mimeType"`
	Size       int64  `json:"size"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
}

// StoredObject 标识已成功写入对象存储的对象。
type StoredObject struct {
	StorageKey string
}

// ObjectStorage 保存并删除处理后的图片对象。
type ObjectStorage interface {
	// Put 保存对象并返回存储键。
	Put(context.Context, string, []byte, string) (StoredObject, error)
	// Delete 删除指定存储键的对象。
	Delete(context.Context, string) error
}

// ProcessOptions 控制一次图片处理操作。
type ProcessOptions struct {
	// Quality 是输出图片质量。
	Quality int
	// MaxWidth 是输出图片最大宽度（像素）。
	MaxWidth int
	// MaxHeight 是输出图片最大高度（像素）。
	MaxHeight int
	// AllowGIF 表示是否允许 GIF 输入。
	AllowGIF bool
	// GIFInputPixels 是 GIF 输入最大像素数。
	GIFInputPixels int64
}

// ProcessedImage 保存编码后的图片及存储所需元数据。
type ProcessedImage struct {
	Buffer    []byte
	MIMEType  string
	Extension string
	Width     int
	Height    int
}

// ImageProcessor 校验、解码、缩放并编码一张图片。
type ImageProcessor interface {
	// Process 校验、处理并编码输入图片。
	Process(context.Context, File, ProcessOptions) (ProcessedImage, error)
}

// BatchUploadFailure 描述一个未保存的文件。
type BatchUploadFailure struct {
	Filename string `json:"filename"`
	Reason   string `json:"reason"`
}

// BatchUploadResult 按输入顺序保存成功和失败文件。
type BatchUploadResult struct {
	Success      []Image              `json:"success"`
	Failed       []BatchUploadFailure `json:"failed"`
	TotalCount   int                  `json:"totalCount"`
	SuccessCount int                  `json:"successCount"`
}

// CleanFilename 移除路径部分、控制字符并截断过长文件名。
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
	return ginext.TruncateUTF16(filename, 255)
}
