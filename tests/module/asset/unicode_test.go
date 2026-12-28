package asset_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type unicodeImageStore struct {
	item    model.AssetImage
	updated string
}

func (s *unicodeImageStore) List(context.Context, uint64, int, int) ([]model.AssetImage, int64, error) {
	return nil, 0, nil
}
func (s *unicodeImageStore) Search(context.Context, []uint64, string, int, int) ([]model.AssetImage, int64, error) {
	return nil, 0, nil
}
func (s *unicodeImageStore) FindByID(_ context.Context, id uint64) (*model.AssetImage, error) {
	if id != s.item.ID {
		return nil, nil
	}
	copy := s.item
	return &copy, nil
}
func (s *unicodeImageStore) FindByName(context.Context, uint64, string, *uint64) (*model.AssetImage, error) {
	return nil, nil
}
func (s *unicodeImageStore) Create(context.Context, *model.AssetImage) error { return nil }
func (s *unicodeImageStore) UpdateName(_ context.Context, _ uint64, name string) error {
	s.updated = name
	s.item.OriginalName = name
	return nil
}
func (s *unicodeImageStore) SoftDelete(context.Context, uint64, time.Time) error { return nil }
func (s *unicodeImageStore) Move(context.Context, uint64, uint64, uint64) error  { return nil }
func (s *unicodeImageStore) SoftDeleteByFolderID(context.Context, uint64, time.Time) error {
	return nil
}

// TestAssetFolderNameUsesJSUTF16AndParentValidationOrder 验证文件夹名称按 JS UTF-16 长度及父级校验顺序处理。
func TestAssetFolderNameUsesJSUTF16AndParentValidationOrder(t *testing.T) {
	folders := &folderStore{}
	service := asset.NewService(asset.Dependencies{Folders: folders, Images: &imageStore{}, Admins: adminConsumer{}, Authorization: authorization{}})
	_, err := service.CreateFolder(context.Background(), "1", asset.FolderRequest{Name: strings.Repeat("😀", 128)})
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeBadRequest || public.Message != "文件夹名称长度必须为 1 到 128 个字符" {
		t.Fatalf("128 emoji folder error = %v", err)
	}
	parent := "999"
	_, err = service.CreateFolder(context.Background(), "1", asset.FolderRequest{Name: "   ", ParentID: &parent})
	if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != "文件夹不存在" {
		t.Fatalf("folder error order = %v", err)
	}
}

// TestAssetImageRenameUsesJSUTF16Slice 验证图片重命名使用 JS UTF-16 截断。
func TestAssetImageRenameUsesJSUTF16Slice(t *testing.T) {
	images := &unicodeImageStore{item: model.AssetImage{
		ID: 7, FolderID: 3, OwnerAdminID: 1, CreatorAdminID: 1,
		OriginalName: "photo.png", StorageKey: "assets/1/3/photo.png", MIMEType: "image/png",
	}}
	service := asset.NewService(asset.Dependencies{Folders: &folderStore{}, Images: images, Admins: adminConsumer{}, Authorization: authorization{}})
	responseValue, err := service.UpdateImage(context.Background(), "1", asset.ImageUpdateRequest{ID: "7", OriginalName: strings.Repeat("😀", 200)})
	if err != nil {
		t.Fatal(err)
	}
	if responseValue.OriginalName != images.updated {
		t.Fatalf("response name did not use stored update: %+v", responseValue)
	}
	if units := utf16Units(images.updated); units != 255 {
		t.Fatalf("updated UTF-16 units=%d, want 255", units)
	}
	if strings.HasSuffix(images.updated, ".png") {
		t.Fatalf("UTF-16 truncation must remove the old extension: %q", images.updated)
	}
}

// TestAssetFolderAndImageWhitespaceNamesFollowNestOrder 验证纯空白文件夹名和图片名可通过 DTO 校验，并在父文件夹或图片不存在时分别返回 CodeNotFound 的“文件夹不存在”与“素材图片不存在”，而非名称错误。
func TestAssetFolderAndImageWhitespaceNamesFollowNestOrder(t *testing.T) {
	folders := &folderStore{}
	images := &unicodeImageStore{item: model.AssetImage{
		ID: 7, FolderID: 3, OwnerAdminID: 1, CreatorAdminID: 1,
		OriginalName: "photo.png", StorageKey: "assets/1/3/photo.png", MIMEType: "image/png",
	}}
	service := asset.NewService(asset.Dependencies{Folders: folders, Images: images, Admins: adminConsumer{}, Authorization: authorization{}})

	var folderRequest asset.FolderRequest
	if err := ginext.JSON(jsonContext(t, `{"name":"   ","parentId":"999"}`), &folderRequest); err != nil {
		t.Fatalf("whitespace folder name must pass Nest DTO validation: %v", err)
	}
	_, err := service.CreateFolder(context.Background(), "1", folderRequest)
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != "文件夹不存在" {
		t.Fatalf("folder whitespace error order = %v", err)
	}

	var imageRequest asset.ImageUpdateRequest
	if err := ginext.JSON(jsonContext(t, `{"id":"999","originalName":"   "}`), &imageRequest); err != nil {
		t.Fatalf("whitespace image name must pass Nest DTO validation: %v", err)
	}
	_, err = service.UpdateImage(context.Background(), "1", imageRequest)
	if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != "素材图片不存在" {
		t.Fatalf("image whitespace error order = %v", err)
	}
}

func jsonContext(t *testing.T, body string) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c
}

func utf16Units(value string) int {
	units := 0
	for _, r := range value {
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return units
}

// TestAssetSearchKeywordUsesValidatorJSLength 验证图片搜索关键词按 validator.js 长度规则校验。
func TestAssetSearchKeywordUsesValidatorJSLength(t *testing.T) {
	service := asset.NewService(asset.Dependencies{Folders: &folderStore{}, Images: &imageStore{}, Admins: adminConsumer{}, Authorization: authorization{}})
	keyword := strings.Repeat("a", 63) + "\u2764\uFE0F"
	if _, err := service.SearchImages(context.Background(), "1", asset.ImageSearchQuery{Keyword: keyword, All: true, Page: 1, PageSize: 20}); err != nil {
		t.Fatalf("asset search rejected validator.js boundary keyword: %v", err)
	}
	over := strings.Repeat("a", 64) + "\u2764\uFE0F"
	if err := (asset.ImageSearchQuery{Keyword: over}).Validate(); err == nil {
		t.Fatal("asset search accepted keyword over validator.js max length")
	}
}
