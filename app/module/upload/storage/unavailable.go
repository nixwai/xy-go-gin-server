package storage

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// UnavailableStorage 在未配置对象存储时拒绝写入。
type UnavailableStorage struct{}

// Put 报告对象存储不可用。
func (UnavailableStorage) Put(context.Context, string, []byte, string) (contract.StoredObject, error) {
	return contract.StoredObject{}, errors.New("对象存储未配置")
}

// Delete 报告对象存储不可用。
func (UnavailableStorage) Delete(context.Context, string) error {
	return errors.New("对象存储未配置")
}
