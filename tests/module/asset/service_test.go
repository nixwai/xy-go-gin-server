package asset_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type adminConsumer struct{}

func (adminConsumer) FindByID(context.Context, string) (*model.Admin, error) {
	return &model.Admin{ID: 1, Username: "root", IsActive: true}, nil
}
func (adminConsumer) ListActive(context.Context) ([]model.Admin, error) {
	return []model.Admin{{ID: 1, Username: "root", IsActive: true}}, nil
}

type authorization struct{}

func (authorization) HasPermission(context.Context, string, string) (bool, error) { return true, nil }

type folderStore struct {
	items   []model.AssetFolder
	created *model.AssetFolder
}

func (s *folderStore) List(context.Context, *uint64) ([]model.AssetFolder, error) {
	return append([]model.AssetFolder(nil), s.items...), nil
}
func (s *folderStore) FindByID(_ context.Context, id uint64) (*model.AssetFolder, error) {
	for _, item := range s.items {
		if item.ID == id {
			copy := item
			return &copy, nil
		}
	}
	return nil, nil
}
func (s *folderStore) FindByName(context.Context, uint64, *uint64, string, *uint64) (*model.AssetFolder, error) {
	return nil, nil
}
func (s *folderStore) ListChildren(context.Context, uint64) ([]model.AssetFolder, error) {
	return nil, nil
}
func (s *folderStore) Create(_ context.Context, item *model.AssetFolder) error {
	item.ID = uint64(len(s.items) + 1)
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt
	s.items = append(s.items, *item)
	s.created = item
	return nil
}
func (s *folderStore) UpdateName(context.Context, uint64, string) error    { return nil }
func (s *folderStore) SoftDelete(context.Context, uint64, time.Time) error { return nil }

type imageStore struct {
	createErr error
	created   *model.AssetImage
}

func (imageStore) List(context.Context, uint64, int, int) ([]model.AssetImage, int64, error) {
	return nil, 0, nil
}
func (imageStore) Search(context.Context, []uint64, string, int, int) ([]model.AssetImage, int64, error) {
	return nil, 0, nil
}
func (imageStore) FindByID(context.Context, uint64) (*model.AssetImage, error) { return nil, nil }
func (imageStore) FindByName(context.Context, uint64, string, *uint64) (*model.AssetImage, error) {
	return nil, nil
}
func (s *imageStore) Create(_ context.Context, item *model.AssetImage) error {
	s.created = item
	return s.createErr
}
func (imageStore) UpdateName(context.Context, uint64, string) error              { return nil }
func (imageStore) SoftDelete(context.Context, uint64, time.Time) error           { return nil }
func (imageStore) Move(context.Context, uint64, uint64, uint64) error            { return nil }
func (imageStore) SoftDeleteByFolderID(context.Context, uint64, time.Time) error { return nil }

type processor struct{}

func (processor) Process(context.Context, upload.File, upload.ProcessOptions) (upload.ProcessedImage, error) {
	return upload.ProcessedImage{Buffer: []byte("processed"), MIMEType: "image/png", Extension: "png", Width: 1, Height: 1}, nil
}

type objectStorage struct{ deleted []string }

func (s *objectStorage) Put(context.Context, string, []byte, string) (upload.StoredObject, error) {
	return upload.StoredObject{StorageKey: "assets/1/1/item.png"}, nil
}
func (s *objectStorage) Delete(_ context.Context, key string) error {
	s.deleted = append(s.deleted, key)
	return nil
}

// TestCreateFolderUsesActorAsDefaultOwner 验证创建文件夹默认使用操作者作为所有者。
func TestCreateFolderUsesActorAsDefaultOwner(t *testing.T) {
	folders := &folderStore{}
	service := asset.NewService(asset.Dependencies{Folders: folders, Images: &imageStore{}, Admins: adminConsumer{}, Authorization: authorization{}})
	result, err := service.CreateFolder(context.Background(), "1", asset.FolderRequest{Name: "  photos  "})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "photos" || result.OwnerID != "1" || folders.created == nil || folders.created.CreatorAdminID != 1 {
		t.Fatalf("unexpected folder: %+v", result)
	}
}

// TestUploadDeletesObjectWhenMetadataCreationFails 验证图片元数据创建失败时删除已上传对象。
func TestUploadDeletesObjectWhenMetadataCreationFails(t *testing.T) {
	objects := &objectStorage{}
	uploader, err := upload.NewService(upload.DefaultOptions(), objects, processor{})
	if err != nil {
		t.Fatal(err)
	}
	images := &imageStore{createErr: errors.New("metadata failed")}
	folders := &folderStore{items: []model.AssetFolder{{ID: 10, OwnerAdminID: 1, Name: "photos"}}}
	service := asset.NewService(asset.Dependencies{Folders: folders, Images: images, Admins: adminConsumer{}, Authorization: authorization{}, Uploads: uploader})
	_, err = service.UploadImages(context.Background(), "1", "10", []upload.File{{OriginalName: "photo.png", MIMEType: "image/png", Buffer: []byte("input")}})
	var internal *response.Error
	if !errors.As(err, &internal) || internal.Code != response.CodeInternal {
		t.Fatalf("expected internal all-failed upload error, got %v", err)
	}
	if len(objects.deleted) != 1 || objects.deleted[0] != "assets/1/1/item.png" {
		t.Fatalf("unexpected compensation: %+v", objects.deleted)
	}
}

// TestUploadImagesReturnsPublicDetailsWhenAllFailForNonDefaultReasons 验证非默认原因全部失败时返回公开失败详情。
func TestUploadImagesReturnsPublicDetailsWhenAllFailForNonDefaultReasons(t *testing.T) {
	uploader, err := upload.NewService(upload.DefaultOptions(), &objectStorage{}, processor{})
	if err != nil {
		t.Fatal(err)
	}
	folders := &folderStore{items: []model.AssetFolder{{ID: 10, OwnerAdminID: 1, Name: "photos"}}}
	service := asset.NewService(asset.Dependencies{Folders: folders, Images: &imageStore{}, Admins: adminConsumer{}, Authorization: authorization{}, Uploads: uploader})
	_, err = service.UploadImages(context.Background(), "1", "10", []upload.File{{OriginalName: "bad.bmp", MIMEType: "image/bmp", Buffer: []byte("bad"), Size: 3}})
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeBadRequest || public.Message != "所有图片上传失败" {
		t.Fatalf("unexpected error: %v", err)
	}
	data, ok := public.Data.(asset.ImageUploadResult)
	if !ok || len(data.Failed) != 1 || data.Failed[0].Reason != "仅支持 JPEG、PNG、WebP、AVIF、TIFF、GIF 图片" {
		t.Fatalf("unexpected public data: %#v", public.Data)
	}
}
