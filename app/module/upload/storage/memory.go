package storage

import (
	"context"
	"sync"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// MemoryStorage stores uploaded objects in process memory for tests and DB-disabled development.
type MemoryStorage struct {
	mu      sync.Mutex
	objects map[string][]byte
}

// NewMemoryStorage creates an empty object store.
func NewMemoryStorage() *MemoryStorage { return &MemoryStorage{objects: make(map[string][]byte)} }

// Put stores a copied object buffer.
func (s *MemoryStorage) Put(_ context.Context, key string, content []byte, _ string) (contract.StoredObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), content...)
	return contract.StoredObject{StorageKey: key}, nil
}

// Delete removes an object if present.
func (s *MemoryStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}
