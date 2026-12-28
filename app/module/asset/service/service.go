package service

import (
	"reflect"

	"github.com/nixwai/xy-go-gin-server/app/module/asset/contract"
)

// Dependencies 保存资源库服务使用的外部能力依赖。
type Dependencies struct {
	Folders       contract.FolderStore
	Images        contract.ImageStore
	Admins        contract.AdminConsumer
	Authorization contract.Authorization
	Uploads       contract.Uploader
}

// Service 管理文件夹树、图片元数据及对象存储补偿。
type Service struct {
	folders       contract.FolderStore
	images        contract.ImageStore
	admins        contract.AdminConsumer
	authorization contract.Authorization
	uploads       contract.Uploader
}

// NewService 使用持久化和能力接口创建资源库服务。
func NewService(dependencies Dependencies) *Service {
	return &Service{
		folders:       dependencies.Folders,
		images:        dependencies.Images,
		admins:        dependencies.Admins,
		authorization: dependencies.Authorization,
		uploads:       normalizeUploader(dependencies.Uploads),
	}
}

// Uploads 返回供传输适配器使用的上传能力。
func (s *Service) Uploads() contract.Uploader {
	if s == nil {
		return nil
	}
	return normalizeUploader(s.uploads)
}

func normalizeUploader(uploader contract.Uploader) contract.Uploader {
	if uploader == nil {
		return nil
	}
	value := reflect.ValueOf(uploader)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		if value.IsNil() {
			return nil
		}
	}
	return uploader
}
