package service

import (
	"reflect"

	"github.com/nixwai/xy-go-gin-server/app/module/asset/contract"
)

// Dependencies contains the cross-module capabilities used by asset workflows.
type Dependencies struct {
	Folders       contract.FolderStore
	Images        contract.ImageStore
	Admins        contract.AdminConsumer
	Authorization contract.Authorization
	Uploads       contract.Uploader
}

// Service manages folder trees, image metadata, and image object compensation.
type Service struct {
	folders       contract.FolderStore
	images        contract.ImageStore
	admins        contract.AdminConsumer
	authorization contract.Authorization
	uploads       contract.Uploader
}

// NewService constructs the asset service from narrow persistence and consumer interfaces.
func NewService(dependencies Dependencies) *Service {
	return &Service{
		folders:       dependencies.Folders,
		images:        dependencies.Images,
		admins:        dependencies.Admins,
		authorization: dependencies.Authorization,
		uploads:       normalizeUploader(dependencies.Uploads),
	}
}

// Uploads returns the narrow upload capability for transport adapters.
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
