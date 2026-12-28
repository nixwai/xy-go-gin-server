//go:build libvips && cgo

package upload_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type libvipsStorage struct {
	objects map[string][]byte
}

func (s *libvipsStorage) Put(_ context.Context, key string, content []byte, _ string) (upload.StoredObject, error) {
	if s.objects == nil {
		s.objects = make(map[string][]byte)
	}
	s.objects[key] = append([]byte(nil), content...)
	return upload.StoredObject{StorageKey: key}, nil
}

func (s *libvipsStorage) Delete(_ context.Context, key string) error {
	delete(s.objects, key)
	return nil
}

// TestLibvipsProcessorMatchesSupportedFormatsAndResizeRules 验证 libvips 处理器支持格式和缩放规则。
func TestLibvipsProcessorMatchesSupportedFormatsAndResizeRules(t *testing.T) {
	store := &libvipsStorage{}
	service, err := upload.NewService(upload.Options{
		Quality:        75,
		MaxWidth:       64,
		MaxHeight:      64,
		MaxFileSize:    1024 * 1024,
		MaxFiles:       10,
		MemoryBudget:   8 * 1024 * 1024,
		Concurrency:    2,
		GIFInputPixels: 10000,
		PublicBaseURL:  "https://cdn.example.test/images",
	}, store, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	pngData := encodePNG(t, 100, 50, color.RGBA{R: 24, G: 160, B: 88, A: 255})
	image, err := service.UploadImage(ctx, upload.File{OriginalName: "wide.png", MIMEType: "image/png", Buffer: pngData, Size: int64(len(pngData))}, "article", "images", true)
	if err != nil {
		t.Fatal(err)
	}
	if image.MIMEType != "image/png" || image.Width != 64 || image.Height != 32 || !strings.HasSuffix(image.StorageKey, ".png") {
		t.Fatalf("unexpected PNG result: %+v", image)
	}

	smallData := encodePNG(t, 20, 10, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	small, err := service.UploadImage(ctx, upload.File{OriginalName: "small.png", MIMEType: "image/png", Buffer: smallData, Size: int64(len(smallData))}, "article", "images", true)
	if err != nil {
		t.Fatal(err)
	}
	if small.Width != 20 || small.Height != 10 {
		t.Fatalf("small image was enlarged: %+v", small)
	}

	jpegData := encodeJPEG(t, 100, 50)
	jpegImage, err := service.UploadImage(ctx, upload.File{OriginalName: "wide.jpg", MIMEType: "image/jpeg", Buffer: jpegData, Size: int64(len(jpegData))}, "article", "images", true)
	if err != nil {
		t.Fatal(err)
	}
	if jpegImage.MIMEType != "image/jpeg" || jpegImage.Width != 64 || jpegImage.Height != 32 || !strings.HasSuffix(jpegImage.StorageKey, ".jpg") {
		t.Fatalf("unexpected JPEG result: %+v", jpegImage)
	}

	gifData := encodeGIF(t, 10, 10)
	gifImage, err := service.UploadImage(ctx, upload.File{OriginalName: "animated.gif", MIMEType: "image/gif", Buffer: gifData, Size: int64(len(gifData))}, "article", "images", true)
	if err != nil {
		t.Fatal(err)
	}
	if gifImage.MIMEType != "image/gif" || gifImage.Width != 10 || gifImage.Height != 10 || !strings.HasSuffix(gifImage.StorageKey, ".gif") {
		t.Fatalf("unexpected GIF result: %+v", gifImage)
	}
	decodedGIF, err := gif.DecodeAll(bytes.NewReader(store.objects[gifImage.StorageKey]))
	if err != nil || len(decodedGIF.Image) != 2 {
		t.Fatalf("animated GIF frames were not preserved: frames=%d err=%v", len(decodedGIF.Image), err)
	}

	_, err = service.UploadImage(ctx, upload.File{OriginalName: "cover.gif", MIMEType: "image/gif", Buffer: gifData, Size: int64(len(gifData))}, "article", "images", false)
	assertBusinessError(t, err, "封面不支持 GIF 图片")

	_, err = service.UploadImage(ctx, upload.File{OriginalName: "mismatch.jpg", MIMEType: "image/jpeg", Buffer: pngData, Size: int64(len(pngData))}, "article", "images", true)
	assertBusinessError(t, err, "图片实际格式与文件类型不一致")
}

// TestLibvipsConvertsWebpAvifAndTiffToWebp 验证 libvips 将 WebP、AVIF、TIFF 转换为 WebP。
func TestLibvipsConvertsWebpAvifAndTiffToWebp(t *testing.T) {
	service, err := upload.NewService(upload.Options{
		Quality:      75,
		MaxWidth:     64,
		MaxHeight:    64,
		MaxFileSize:  1024 * 1024,
		MaxFiles:     10,
		MemoryBudget: 8 * 1024 * 1024,
		Concurrency:  1,
	}, &libvipsStorage{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixtures := []struct {
		name, mime, encoded string
	}{
		{"sample.webp", "image/webp", "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoIAAYAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA="},
		{"sample.avif", "image/avif", "AAAAHGZ0eXBhdmlmAAAAAG1pZjFhdmlmbWlhZgAAANZtZXRhAAAAAAAAACFoZGxyAAAAAAAAAABwaWN0AAAAAAAAAAAAAAAAAAAAACJpbG9jAAAAAERAAAEAAQAAAAAA+gABAAAAAAAAACUAAAAjaWluZgAAAAAAAQAAABVpbmZlAgAAAAABAABhdjAxAAAAAA5waXRtAAAAAAABAAAAVmlwcnAAAAA4aXBjbwAAAAxhdjFDgSACAAAAABRpc3BlAAAAAAAAAAgAAAAGAAAAEHBpeGkAAAAAAwgICAAAABZpcG1hAAAAAAAAAAEAAQOBAgMAAAAtbWRhdBIACgg4CL1pAQ0GkDIXGUJjBMAANAAAkEDJHGFLjRrWEFSx+yA="},
		{"sample.tiff", "image/tiff", "SUkqADYAAAD/2P/AABEIAAYACAMBIgACEQEDEQH/2gAMAwEAAhEDEQA/APOqKKK+OP6RP//ZEQAAAQMAAQAAAAgAAAABAQMAAQAAAAYAAAACAQMAAwAAABgBAAADAQMAAQAAAAcAAAAGAQMAAQAAAAYAAAARAQQAAQAAAAgAAAASAQMAAQAAAAEAAAAVAQMAAQAAAAMAAAAWAQMAAQAAAAABAAAXAQQAAQAAAC4AAAAaAQUAAQAAAAgBAAAbAQUAAQAAABABAAAcAQMAAQAAAAEAAAAoAQMAAQAAAAIAAABTAQMAAwAAAB4BAABbAQcAPgIAAFQBAAAUAgUABgAAACQBAAAAAAAAMzPLAAAACAAzM8sAAAAIAAgACAAIAAEAAQABAAAAAAABAAAA/wAAAAEAAACAAAAAAQAAAP8AAAABAAAAgAAAAAEAAAD/AAAAAQAAAP/Y/9sAQwAGBAUGBQQGBgUGBwcGCAoQCgoJCQoUDg8MEBcUGBgXFBYWGh0lHxobIxwWFiAsICMmJykqKRkfLTAtKDAlKCko/9sAQwEHBwcKCAoTCgoTKBoWGigoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgo/8QAHwAAAQUBAQEBAQEAAAAAAAAAAAECAwQFBgcICQoL/8QAtRAAAgEDAwIEAwUFBAQAAAF9AQIDAAQRBRIhMUEGE1FhByJxFDKBkaEII0KxwRVS0fAkM2JyggkKFhcYGRolJicoKSo0NTY3ODk6Q0RFRkdISUpTVFVWV1hZWmNkZWZnaGlqc3R1dnd4eXqDhIWGh4iJipKTlJWWl5iZmqKjpKWmp6ipqrKztLW2t7i5usLDxMXGx8jJytLT1NXW19jZ2uHi4+Tl5ufo6erx8vP09fb3+Pn6/8QAHwEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoL/8QAtREAAgECBAQDBAcFBAQAAQJ3AAECAxEEBSExBhJBUQdhcRMiMoEIFEKRobHBCSMzUvAVYnLRChYkNOEl8RcYGRomJygpKjU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6goOEhYaHiImKkpOUlZaXmJmaoqOkpaanqKmqsrO0tba3uLm6wsPExcbHyMnK0tPU1dbX2Nna4uPk5ebn6Onq8vP09fb3+Pn6/9k="},
	}
	ctx := context.Background()
	for _, fixture := range fixtures {
		data, decodeErr := base64.StdEncoding.DecodeString(fixture.encoded)
		if decodeErr != nil {
			t.Fatalf("%s fixture: %v", fixture.name, decodeErr)
		}
		image, uploadErr := service.UploadImage(ctx, upload.File{OriginalName: fixture.name, MIMEType: fixture.mime, Buffer: data, Size: int64(len(data))}, "article", "images", true)
		if uploadErr != nil {
			t.Fatalf("%s upload failed: %v", fixture.name, uploadErr)
		}
		if image.MIMEType != "image/webp" || !strings.HasSuffix(image.StorageKey, ".webp") || image.Width != 8 || image.Height != 6 {
			t.Fatalf("unexpected %s result: %+v", fixture.name, image)
		}
	}
}

// TestLibvipsProcessorEnforcesGIFPixelLimit 验证 libvips 处理器执行 GIF 像素上限。
func TestLibvipsProcessorEnforcesGIFPixelLimit(t *testing.T) {
	service, err := upload.NewService(upload.Options{
		Quality:        75,
		MaxWidth:       64,
		MaxHeight:      64,
		MaxFileSize:    1024 * 1024,
		MaxFiles:       10,
		MemoryBudget:   8 * 1024 * 1024,
		Concurrency:    1,
		GIFInputPixels: 10,
	}, &libvipsStorage{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	data := encodeGIF(t, 10, 10)
	_, err = service.UploadImage(context.Background(), upload.File{OriginalName: "large.gif", MIMEType: "image/gif", Buffer: data, Size: int64(len(data))}, "article", "images", true)
	assertBusinessError(t, err, "图片处理失败，请检查文件格式")
}

func assertBusinessError(t *testing.T, err error, message string) {
	t.Helper()
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeBadRequest || public.Message != message {
		t.Fatalf("unexpected error: %v", err)
	}
}

func encodePNG(t *testing.T, width, height int, fill color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fill)
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func encodeJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 24, G: 160, B: 88, A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func encodeGIF(t *testing.T, width, height int) []byte {
	t.Helper()
	palette := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, width, height), palette)
	second := image.NewPaletted(image.Rect(0, 0, width, height), palette)
	for index := range second.Pix {
		second.Pix[index] = 1
	}
	var buffer bytes.Buffer
	if err := gif.EncodeAll(&buffer, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

// TestLibvipsCoverGIFCheckPrecedesMIMEMismatch 验证封面 GIF 检查优先于 MIME 不匹配错误。
func TestLibvipsCoverGIFCheckPrecedesMIMEMismatch(t *testing.T) {
	service, err := upload.NewService(upload.Options{
		Quality: 75, MaxWidth: 64, MaxHeight: 64, MaxFileSize: 1024 * 1024,
		MaxFiles: 10, MemoryBudget: 8 * 1024 * 1024, Concurrency: 1, GIFInputPixels: 10000,
	}, &libvipsStorage{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	gifData := encodeGIF(t, 10, 10)
	_, err = service.UploadImage(context.Background(), upload.File{
		OriginalName: "disguised.png", MIMEType: "image/png", Buffer: gifData, Size: int64(len(gifData)),
	}, "article", "images", false)
	assertBusinessError(t, err, "封面不支持 GIF 图片")
}
