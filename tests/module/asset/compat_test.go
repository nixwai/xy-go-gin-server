package asset_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	assetservice "github.com/nixwai/xy-go-gin-server/app/module/asset/service"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
)

var _ func(asset.Dependencies) *asset.Service = asset.NewService
var _ func(asset.Dependencies) *asset.Module = asset.NewModule

func legacyDependencyFieldCompileCheck() {
	var dependencies asset.Dependencies
	var uploader *upload.Service
	var concrete *upload.Service = dependencies.Uploads
	dependencies.Uploads = uploader
	_ = asset.Dependencies{Uploads: uploader}
	_ = concrete
}

var _ = legacyDependencyFieldCompileCheck

type typedNilUploader struct{}

func (*typedNilUploader) UploadImage(context.Context, upload.File, string, string, bool) (upload.Image, error) {
	return upload.Image{}, nil
}
func (*typedNilUploader) DeleteObject(context.Context, string) error { return nil }
func (*typedNilUploader) PublicURL(string) string                    { return "" }
func (*typedNilUploader) GetMemoryBudget() int64                     { return 0 }
func (*typedNilUploader) ParseMultipartPartialValues(*gin.Context, string, ...string) ([]upload.File, map[string][]string, error) {
	return nil, nil, nil
}

// TestAssetUploadUnavailableBoundariesDoNotPanic 验证资源上传不可用边界不会 panic。
func TestAssetUploadUnavailableBoundariesDoNotPanic(t *testing.T) {
	var typedNil *upload.Service
	var typedNilFake *typedNilUploader
	module := asset.NewGormModule(nil, nil, nil, nil)
	cases := []struct {
		name    string
		handler *asset.Handler
	}{
		{name: "gorm module nil uploader", handler: module.Handler},
		{name: "module typed nil concrete uploader", handler: asset.NewModule(asset.Dependencies{Uploads: typedNil}).Handler},
		{name: "service typed nil concrete uploader", handler: asset.NewHandler(asset.NewService(asset.Dependencies{Uploads: typedNil}))},
		{name: "service typed nil fake uploader", handler: asset.NewHandler(assetservice.NewService(assetservice.Dependencies{Uploads: typedNilFake}))},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			status, body := serveAssetUpload(t, test.handler)
			if status != http.StatusInternalServerError {
				t.Fatalf("status = %d, body = %s", status, body)
			}
			var envelope struct {
				Code int `json:"code"`
			}
			if err := json.Unmarshal(body, &envelope); err != nil {
				t.Fatal(err)
			}
			if envelope.Code != 50000 {
				t.Fatalf("code = %d, body = %s", envelope.Code, body)
			}
		})
	}
}

// TestAssetServiceNormalizesTypedNilUploader 验证资源服务会规范化带类型的 nil 上传器。
func TestAssetServiceNormalizesTypedNilUploader(t *testing.T) {
	var typedNil *upload.Service
	services := []*asset.Service{
		asset.NewService(asset.Dependencies{Uploads: typedNil}),
		assetservice.NewService(assetservice.Dependencies{Uploads: (*typedNilUploader)(nil)}),
	}
	for _, service := range services {
		if service.Uploads() != nil {
			t.Fatalf("typed-nil uploader was not normalized: %#v", service.Uploads())
		}
		if _, err := service.UploadImages(context.Background(), "1", "1", nil); err == nil {
			t.Fatal("typed-nil uploader must return an unavailable error")
		}
	}
}

// TestAssetHandlerUploadsThroughConcreteUploadService 验证资源处理器通过具体上传服务执行上传。
func TestAssetHandlerUploadsThroughConcreteUploadService(t *testing.T) {
	objects := &objectStorage{}
	uploader, err := upload.NewService(upload.DefaultOptions(), objects, processor{})
	if err != nil {
		t.Fatal(err)
	}
	module := asset.NewGormModule(nil, adminConsumer{}, authorization{}, uploader)
	if module.Service.Uploads() == nil {
		t.Fatal("concrete upload service was not retained")
	}
	module = asset.NewModule(asset.Dependencies{
		Folders:       &folderStore{items: []model.AssetFolder{{ID: 10, OwnerAdminID: 1, Name: "photos"}}},
		Images:        &imageStore{},
		Admins:        adminConsumer{},
		Authorization: authorization{},
		Uploads:       uploader,
	})
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	asset.RegisterRoutes(engine.Group("/api"), module.Handler, guard)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("folderId", "10"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="files"; filename="photo.png"`},
		"Content-Type":        {"image/png"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("image")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/asset/image/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer test-token")
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			SuccessCount int `json:"successCount"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Code != 0 || envelope.Data.SuccessCount != 1 {
		t.Fatalf("unexpected upload envelope: %s", recorder.Body.String())
	}
}

func serveAssetUpload(t *testing.T, handler *asset.Handler) (int, []byte) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/upload", handler.UploadImages)
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/upload", nil))
	return recorder.Code, recorder.Body.Bytes()
}
