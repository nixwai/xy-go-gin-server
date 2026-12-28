//go:build !libvips || !cgo

package upload_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/upload"
)

type processor struct{}

func (processor) Process(_ context.Context, file upload.File, _ upload.ProcessOptions) (upload.ProcessedImage, error) {
	return upload.ProcessedImage{
		Buffer:    append([]byte(nil), file.Buffer...),
		MIMEType:  file.MIMEType,
		Extension: "png",
		Width:     10,
		Height:    20,
	}, nil
}

type storage struct {
	mu      sync.Mutex
	objects map[string][]byte
	deleted []string
	failOn  string
}

func (s *storage) Put(_ context.Context, key string, content []byte, _ string) (upload.StoredObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failOn != "" && strings.Contains(string(content), s.failOn) {
		return upload.StoredObject{}, errors.New("storage failed")
	}
	if s.objects == nil {
		s.objects = make(map[string][]byte)
	}
	s.objects[key] = append([]byte(nil), content...)
	return upload.StoredObject{StorageKey: key}, nil
}

func (s *storage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleted = append(s.deleted, key)
	delete(s.objects, key)
	return nil
}

func newService(t *testing.T, store *storage) *upload.Service {
	t.Helper()
	service, err := upload.NewService(upload.Options{
		Quality:        75,
		MaxWidth:       100,
		MaxHeight:      100,
		MaxFileSize:    1024,
		MaxFiles:       3,
		MemoryBudget:   2048,
		Concurrency:    2,
		GIFInputPixels: 1000,
		PublicBaseURL:  "https://cdn.example.test/resources",
	}, store, processor{})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// TestUploadImageUsesConfiguredPrefixAndPublishesOnlyAfterStorage 验证上传使用配置前缀，并仅在存储后发布。
func TestUploadImageUsesConfiguredPrefixAndPublishesOnlyAfterStorage(t *testing.T) {
	store := &storage{}
	service := newService(t, store)
	image, err := service.UploadImage(context.Background(), upload.File{
		OriginalName: "folder/photo.png",
		MIMEType:     "image/png",
		Buffer:       []byte("ok"),
		Size:         2,
	}, "asset", "assets/1/2", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(image.StorageKey, "assets/1/2/") || image.MIMEType != "image/png" || image.Width != 10 || image.Height != 20 {
		t.Fatalf("unexpected image: %+v", image)
	}
	if got := service.PublicURL(image.StorageKey); !strings.HasPrefix(got, "https://cdn.example.test/resources/assets/1/2/") {
		t.Fatalf("unexpected public URL: %s", got)
	}
}

// TestBatchUploadPreservesOrderAndReturnsPartialFailures 验证批量上传保留顺序并返回部分失败。
func TestBatchUploadPreservesOrderAndReturnsPartialFailures(t *testing.T) {
	store := &storage{failOn: "bad"}
	service := newService(t, store)
	result, err := service.BatchUploadImages(context.Background(), []upload.File{
		{OriginalName: "one.png", MIMEType: "image/png", Buffer: []byte("one")},
		{OriginalName: "bad.png", MIMEType: "image/png", Buffer: []byte("bad")},
		{OriginalName: "three.png", MIMEType: "image/png", Buffer: []byte("three")},
	}, "asset")
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 3 || result.SuccessCount != 2 || len(result.Failed) != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Failed[0].Filename != "bad.png" || len(result.Success) != 2 {
		t.Fatalf("unexpected failures: %+v", result.Failed)
	}
}

// TestServiceRejectsEmptyBatchBeforeStorage 验证上传服务在存储前拒绝空批次。
func TestServiceRejectsEmptyBatchBeforeStorage(t *testing.T) {
	store := &storage{}
	service := newService(t, store)
	if _, err := service.BatchUploadImages(context.Background(), nil, "asset"); err == nil {
		t.Fatal("expected empty batch error")
	}
	if len(store.objects) != 0 {
		t.Fatal("storage should not be called")
	}
}

// TestDefaultProcessorReportsLibvipsRequirementWithoutBuildTag 验证未启用 libvips 或 CGO 时 ErrLibvipsUnavailable 非 nil，且默认处理器使图片上传返回该错误。
func TestDefaultProcessorReportsLibvipsRequirementWithoutBuildTag(t *testing.T) {
	if err := upload.ErrLibvipsUnavailable; err == nil {
		t.Fatal("expected explicit libvips error")
	}
	service, err := upload.NewService(upload.DefaultOptions(), &storage{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.UploadImage(context.Background(), upload.File{MIMEType: "image/png", Buffer: []byte("data")}, "asset", "assets", true)
	if !errors.Is(err, upload.ErrLibvipsUnavailable) {
		t.Fatalf("expected libvips error, got %v", err)
	}
}

// TestUploadImageChecksFormatBeforeFileSize 验证上传在文件大小前检查格式。
func TestUploadImageChecksFormatBeforeFileSize(t *testing.T) {
	service := newService(t, &storage{})
	_, err := service.UploadImage(context.Background(), upload.File{
		OriginalName: "unsupported.bmp",
		MIMEType:     "image/bmp",
		Buffer:       make([]byte, 2048),
		Size:         2048,
	}, "asset", "", true)
	if err == nil || !strings.Contains(err.Error(), "仅支持 JPEG、PNG、WebP、AVIF、TIFF、GIF 图片") {
		t.Fatalf("expected format error before size error, got %v", err)
	}
}

// TestStubCoverGIFCheckPrecedesUnavailableProcessor 验证封面 GIF 检查优先于处理器不可用错误。
func TestStubCoverGIFCheckPrecedesUnavailableProcessor(t *testing.T) {
	service, err := upload.NewService(upload.DefaultOptions(), &storage{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.UploadImage(context.Background(), upload.File{
		OriginalName: "disguised.png", MIMEType: "image/png", Buffer: []byte("GIF89a-disguised"),
	}, "article", "images", false)
	if err == nil || !strings.Contains(err.Error(), "封面不支持 GIF 图片") {
		t.Fatalf("expected cover GIF error, got %v", err)
	}
	_, err = service.UploadImage(context.Background(), upload.File{
		OriginalName: "plain.png", MIMEType: "image/png", Buffer: []byte("plain-image"),
	}, "article", "images", false)
	if !errors.Is(err, upload.ErrLibvipsUnavailable) {
		t.Fatalf("non-GIF cover must still report unavailable processor, got %v", err)
	}
}
