package storage

import (
	"context"
	"sync"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// MemoryStorage 为测试和无数据库开发在进程内存中保存上传对象。
type MemoryStorage struct {
	mu      sync.Mutex
	objects map[string][]byte
}

// NewMemoryStorage 创建空的对象存储。
func NewMemoryStorage() *MemoryStorage { return &MemoryStorage{objects: make(map[string][]byte)} }

// Put 保存对象缓冲区的副本。
func (s *MemoryStorage) Put(_ context.Context, key string, content []byte, _ string) (contract.StoredObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), content...)
	return contract.StoredObject{StorageKey: key}, nil
}

// Delete 删除存在的对象。
func (s *MemoryStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}
