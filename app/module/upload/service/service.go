package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/processor"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

const (
	imageFormatNotSupported = "仅支持 JPEG、PNG、WebP、AVIF、TIFF、GIF 图片"
	imageFormatMismatch     = "图片实际格式与文件类型不一致"
	uploadFailureReasonText = "图片上传失败，请稍后重试"
)

// Service validates, processes, stores, and publishes image resources.
type Service struct {
	options   contract.Options
	storage   contract.ObjectStorage
	processor contract.ImageProcessor
}

// New constructs an upload service with explicit storage and processing dependencies.
func New(options contract.Options, storage contract.ObjectStorage, imageProcessor contract.ImageProcessor) (*Service, error) {
	if storage == nil {
		return nil, errors.New("upload object storage is required")
	}
	options = normalizeOptions(options)
	if imageProcessor == nil {
		imageProcessor = processor.New()
	}
	return &Service{options: options, storage: storage, processor: imageProcessor}, nil
}

// Options returns the normalized upload options used by this service instance.
func (s *Service) Options() contract.Options { return s.options }

// GetMemoryBudget returns the maximum processed bytes retained for one batch.
func (s *Service) GetMemoryBudget() int64 { return s.options.MemoryBudget }

// MaxFiles returns the maximum number of multipart files accepted by one request.
func (s *Service) MaxFiles() int { return s.options.MaxFiles }

// UploadImage processes and stores one image.
func (s *Service) UploadImage(ctx context.Context, file contract.File, category, keyPrefix string, allowGIF bool) (contract.Image, error) {
	normalizedCategory, err := normalizeCategory(category)
	if err != nil {
		return contract.Image{}, err
	}
	if err := s.validateFile(file); err != nil {
		return contract.Image{}, err
	}
	processed, err := s.processImage(ctx, file, allowGIF)
	if err != nil {
		return contract.Image{}, err
	}
	return s.uploadProcessedImage(ctx, processed, normalizedCategory, keyPrefix)
}

// ValidateBatch validates every input before any image is processed or stored.
func (s *Service) ValidateBatch(files []contract.File) error {
	if len(files) == 0 {
		return response.New(response.CodeBadRequest, "请选择要上传的图片")
	}
	if len(files) > s.options.MaxFiles {
		return response.New(response.CodeBadRequest, fmt.Sprintf("最多支持上传 %d 张图片", s.options.MaxFiles))
	}
	var total int64
	for _, file := range files {
		if err := s.validateFile(file); err != nil {
			return err
		}
		total += int64(len(file.Buffer))
		if total > s.options.MemoryBudget {
			return response.New(response.CodeBadRequest, fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.options.MemoryBudget))
		}
	}
	return nil
}

// BatchUploadImages processes all inputs and stores successful files in input order.
func (s *Service) BatchUploadImages(ctx context.Context, files []contract.File, category string) (contract.BatchUploadResult, error) {
	if err := s.ValidateBatch(files); err != nil {
		return contract.BatchUploadResult{}, err
	}
	normalizedCategory, err := normalizeCategory(category)
	if err != nil {
		return contract.BatchUploadResult{}, err
	}
	processed, err := s.processBatch(ctx, files)
	if err != nil {
		return contract.BatchUploadResult{}, err
	}

	result := contract.BatchUploadResult{
		Success:    make([]contract.Image, 0, len(files)),
		Failed:     make([]contract.BatchUploadFailure, 0),
		TotalCount: len(files),
	}
	for start := 0; start < len(processed); start += s.options.Concurrency {
		end := start + s.options.Concurrency
		if end > len(processed) {
			end = len(processed)
		}
		batch := make([]uploadAttempt, end-start)
		var wait sync.WaitGroup
		for index := start; index < end; index++ {
			wait.Add(1)
			go func(local, itemIndex int) {
				defer wait.Done()
				batch[local].image, batch[local].err = s.uploadProcessedImage(ctx, processed[itemIndex], normalizedCategory, "")
			}(index-start, index)
		}
		wait.Wait()
		for index := start; index < end; index++ {
			attempt := batch[index-start]
			if attempt.err != nil {
				result.Failed = append(result.Failed, contract.BatchUploadFailure{
					Filename: contract.CleanFilename(files[index].OriginalName),
					Reason:   failureReason(attempt.err),
				})
				continue
			}
			result.Success = append(result.Success, attempt.image)
			result.SuccessCount++
		}
	}
	if result.SuccessCount == 0 {
		return contract.BatchUploadResult{}, allFailedError(result)
	}
	return result, nil
}

// DeleteObject removes an object after a metadata transaction rolls back.
func (s *Service) DeleteObject(ctx context.Context, storageKey string) error {
	if strings.TrimSpace(storageKey) == "" {
		return response.New(response.CodeBadRequest, "资源地址无效")
	}
	return s.storage.Delete(ctx, storageKey)
}

// PublicURL converts a storage key into a public resource URL.
func (s *Service) PublicURL(storageKey string) string {
	key := strings.Trim(storageKey, "/")
	if key == "" {
		return ""
	}
	rawBase := strings.TrimSpace(s.options.PublicBaseURL)
	base := strings.TrimRight(rawBase, "/")
	if base == "" && rawBase != "/" && s.options.OSSBucket != "" && s.options.OSSRegion != "" {
		base = "https://" + s.options.OSSBucket + "." + s.options.OSSRegion + ".aliyuncs.com"
	}
	if base == "" && rawBase != "/" {
		return ""
	}
	parts := strings.Split(key, "/")
	for index, part := range parts {
		parts[index] = url.PathEscape(part)
	}
	encoded := strings.Join(parts, "/")
	if rawBase == "/" {
		return "/" + encoded
	}
	return base + "/" + encoded
}

type uploadAttempt struct {
	image contract.Image
	err   error
}

func (s *Service) processBatch(ctx context.Context, files []contract.File) ([]contract.ProcessedImage, error) {
	processed := make([]contract.ProcessedImage, len(files))
	for start := 0; start < len(files); start += s.options.Concurrency {
		end := start + s.options.Concurrency
		if end > len(files) {
			end = len(files)
		}
		var firstErr error
		var lock sync.Mutex
		var wait sync.WaitGroup
		for index := start; index < end; index++ {
			local := index
			wait.Add(1)
			go func() {
				defer wait.Done()
				item, itemErr := s.processImage(ctx, files[local], true)
				if itemErr != nil {
					lock.Lock()
					if firstErr == nil {
						firstErr = itemErr
					}
					lock.Unlock()
					return
				}
				processed[local] = item
			}()
		}
		wait.Wait()
		if firstErr != nil {
			return nil, firstErr
		}
	}
	var total int64
	for _, item := range processed {
		total += int64(len(item.Buffer))
		if total > s.options.MemoryBudget {
			return nil, response.New(response.CodeBadRequest, fmt.Sprintf("处理后图片总大小不能超过 %d 字节", s.options.MemoryBudget))
		}
	}
	return processed, nil
}

func (s *Service) processImage(ctx context.Context, file contract.File, allowGIF bool) (contract.ProcessedImage, error) {
	if !allowGIF && (file.MIMEType == "image/gif" || isGIFBuffer(file.Buffer)) {
		return contract.ProcessedImage{}, response.New(response.CodeBadRequest, "封面不支持 GIF 图片")
	}
	options := contract.ProcessOptions{
		Quality:        s.options.Quality,
		MaxWidth:       s.options.MaxWidth,
		MaxHeight:      s.options.MaxHeight,
		AllowGIF:       allowGIF,
		GIFInputPixels: s.options.GIFInputPixels,
	}
	processed, err := s.processor.Process(ctx, file, options)
	if err == nil {
		return processed, nil
	}
	if errors.Is(err, contract.ErrLibvipsUnavailable) {
		return contract.ProcessedImage{}, &response.Error{Status: 500, Code: response.CodeInternal, Message: "图片处理服务不可用，请使用带 libvips 的构建", Expose: true, Cause: contract.ErrLibvipsUnavailable}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return contract.ProcessedImage{}, err
	}
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "format does not match"):
		return contract.ProcessedImage{}, response.New(response.CodeBadRequest, imageFormatMismatch)
	case strings.Contains(message, "unsupported image mime"):
		return contract.ProcessedImage{}, response.New(response.CodeBadRequest, imageFormatNotSupported)
	case strings.Contains(message, "gif images are not allowed"):
		return contract.ProcessedImage{}, response.New(response.CodeBadRequest, "封面不支持 GIF 图片")
	default:
		return contract.ProcessedImage{}, response.New(response.CodeBadRequest, "图片处理失败，请检查文件格式")
	}
}

func isGIFBuffer(buffer []byte) bool {
	return len(buffer) >= 6 && (string(buffer[:6]) == "GIF87a" || string(buffer[:6]) == "GIF89a")
}
func (s *Service) uploadProcessedImage(ctx context.Context, processed contract.ProcessedImage, category, keyPrefix string) (contract.Image, error) {
	prefix, err := normalizeKeyPrefix(keyPrefix, category)
	if err != nil {
		return contract.Image{}, err
	}
	random, err := randomSuffix()
	if err != nil {
		return contract.Image{}, internalUploadError(err)
	}
	key := fmt.Sprintf("%s/%d-%s.%s", prefix, time.Now().UnixMilli(), random, processed.Extension)
	stored, err := s.storage.Put(ctx, key, processed.Buffer, processed.MIMEType)
	if err != nil {
		return contract.Image{}, internalUploadError(err)
	}
	if strings.TrimSpace(stored.StorageKey) == "" {
		return contract.Image{}, internalUploadError(errors.New("object storage returned an empty key"))
	}
	return contract.Image{
		StorageKey: stored.StorageKey,
		Category:   category,
		MIMEType:   processed.MIMEType,
		Size:       int64(len(processed.Buffer)),
		Width:      processed.Width,
		Height:     processed.Height,
	}, nil
}

func (s *Service) validateFile(file contract.File) error {
	if len(file.Buffer) == 0 {
		return response.New(response.CodeBadRequest, "图片文件不能为空")
	}
	if _, ok := inputMIMETypes[file.MIMEType]; !ok {
		return response.New(response.CodeBadRequest, imageFormatNotSupported)
	}
	if file.Size > s.options.MaxFileSize || int64(len(file.Buffer)) > s.options.MaxFileSize {
		return response.New(response.CodeBadRequest, fmt.Sprintf("图片大小不能超过 %d 字节", s.options.MaxFileSize))
	}
	return nil
}

func normalizeOptions(options contract.Options) contract.Options {
	defaults := DefaultOptions()
	if options.Quality == 0 {
		options.Quality = defaults.Quality
	}
	if options.MaxWidth == 0 {
		options.MaxWidth = defaults.MaxWidth
	}
	if options.MaxHeight == 0 {
		options.MaxHeight = defaults.MaxHeight
	}
	if options.MaxFileSize == 0 {
		options.MaxFileSize = defaults.MaxFileSize
	}
	if options.MaxFiles == 0 {
		options.MaxFiles = defaults.MaxFiles
	}
	if options.MemoryBudget == 0 {
		options.MemoryBudget = defaults.MemoryBudget
	}
	if options.Concurrency == 0 {
		options.Concurrency = defaults.Concurrency
	}
	if options.GIFInputPixels == 0 {
		options.GIFInputPixels = defaults.GIFInputPixels
	}
	return options
}

// DefaultOptions returns the NestJS-compatible image defaults.
func DefaultOptions() contract.Options {
	return contract.Options{
		Quality:        contract.DefaultQuality,
		MaxWidth:       contract.DefaultMaxWidth,
		MaxHeight:      contract.DefaultMaxHeight,
		MaxFileSize:    contract.DefaultMaxFileSize,
		MaxFiles:       contract.DefaultMaxFiles,
		MemoryBudget:   contract.DefaultMemoryBudget,
		Concurrency:    contract.DefaultConcurrency,
		GIFInputPixels: contract.DefaultGIFInputPixels,
	}
}

var inputMIMETypes = map[string]struct{}{
	"image/jpeg": {}, "image/png": {}, "image/webp": {},
	"image/avif": {}, "image/tiff": {}, "image/gif": {},
}

func normalizeCategory(category string) (string, error) {
	if category == "" {
		category = contract.DefaultCategory
	}
	if len(category) > 64 || !contract.CategoryPattern.MatchString(category) {
		return "", response.New(response.CodeBadRequest, "图片分类格式无效")
	}
	return category, nil
}

func normalizeKeyPrefix(prefix, category string) (string, error) {
	if prefix == "" {
		return "images/" + category, nil
	}
	prefix = strings.Trim(prefix, "/")
	if prefix == "" || strings.Contains(prefix, "\\") {
		return "", response.New(response.CodeBadRequest, "资源目录无效")
	}
	for _, part := range strings.Split(prefix, "/") {
		if part == "" || part == "." || part == ".." {
			return "", response.New(response.CodeBadRequest, "资源目录无效")
		}
	}
	return prefix, nil
}

func randomSuffix() (string, error) {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}

func internalUploadError(err error) error {
	failure := response.New(response.CodeInternal, "图片上传失败，请稍后重试")
	failure.Status = 500
	_ = err
	return failure
}

func failureReason(err error) string {
	var public *response.Error
	if errors.As(err, &public) && public != nil {
		if strings.HasPrefix(public.Message, "图片大小不能超过") {
			return public.Message
		}
		switch public.Message {
		case "图片文件不能为空", imageFormatNotSupported, imageFormatMismatch, "图片处理失败，请检查文件格式", uploadFailureReasonText:
			return public.Message
		}
	}
	return uploadFailureReasonText
}

func allFailedError(result contract.BatchUploadResult) error {
	failure := response.New(response.CodeBadRequest, "所有图片上传失败")
	failure.Data = contract.BatchUploadResult{
		Success:      []contract.Image{},
		Failed:       result.Failed,
		TotalCount:   result.TotalCount,
		SuccessCount: 0,
	}
	return failure
}
