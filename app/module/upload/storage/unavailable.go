package storage

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// UnavailableStorage rejects writes when object storage is not configured.
type UnavailableStorage struct{}

// Put reports that object storage is unavailable.
func (UnavailableStorage) Put(context.Context, string, []byte, string) (contract.StoredObject, error) {
	return contract.StoredObject{}, errors.New("对象存储未配置")
}

// Delete reports that object storage is unavailable.
func (UnavailableStorage) Delete(context.Context, string) error {
	return errors.New("对象存储未配置")
}
