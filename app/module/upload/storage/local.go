package storage

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// DefaultLocalStorageDir 是未配置 OSS 时使用的工作目录相对本地存储目录。
const DefaultLocalStorageDir = "uploads"

// LocalStorage 在本地文件系统根目录下保存处理后的对象。
type LocalStorage struct {
	root string
}

// NewLocalStorage 创建以 dir 为根目录的本地对象存储。
func NewLocalStorage(dir string) (*LocalStorage, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = DefaultLocalStorageDir
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, err
	}
	return &LocalStorage{root: root}, nil
}

// Root 返回存储使用的绝对文件系统根目录。
func (s *LocalStorage) Root() string {
	if s == nil {
		return ""
	}
	return s.root
}

// Put 原子写入单个对象并返回规范化后的存储键。
func (s *LocalStorage) Put(ctx context.Context, key string, content []byte, _ string) (contract.StoredObject, error) {
	if s == nil || s.root == "" {
		return contract.StoredObject{}, errors.New("local storage is not initialized")
	}
	if err := ctx.Err(); err != nil {
		return contract.StoredObject{}, err
	}
	if len(content) == 0 {
		return contract.StoredObject{}, errors.New("local storage object is empty")
	}
	normalized, err := cleanLocalKey(key)
	if err != nil {
		return contract.StoredObject{}, err
	}
	target := filepath.Join(s.root, filepath.FromSlash(normalized))
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return contract.StoredObject{}, err
	}
	file, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return contract.StoredObject{}, err
	}
	tempName := file.Name()
	defer func() {
		if tempName != "" {
			_ = os.Remove(tempName)
		}
	}()
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return contract.StoredObject{}, err
	}
	if err := file.Chmod(0o640); err != nil {
		_ = file.Close()
		return contract.StoredObject{}, err
	}
	if err := file.Close(); err != nil {
		return contract.StoredObject{}, err
	}
	if err := os.Rename(tempName, target); err != nil {
		return contract.StoredObject{}, err
	}
	tempName = ""
	return contract.StoredObject{StorageKey: normalized}, nil
}

// Delete 删除单个对象；对象已不存在时仍视为删除成功。
func (s *LocalStorage) Delete(ctx context.Context, key string) error {
	if s == nil || s.root == "" {
		return errors.New("local storage is not initialized")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	normalized, err := cleanLocalKey(key)
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(s.root, filepath.FromSlash(normalized)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// FileServer 仅提供本地存储根目录下的普通文件。
func (s *LocalStorage) FileServer() http.Handler {
	if s == nil || s.root == "" {
		return nil
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		cleaned := path.Clean("/" + r.URL.Path)
		if cleaned == "/" {
			http.NotFound(w, r)
			return
		}
		root, err := os.OpenRoot(s.root)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer root.Close()
		file, err := root.Open(strings.TrimPrefix(cleaned, "/"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	})
}

func cleanLocalKey(key string) (string, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(key), "\\", "/")
	normalized = strings.TrimPrefix(normalized, "/")
	if normalized == "" || strings.ContainsRune(normalized, '\x00') {
		return "", errors.New("invalid local storage key")
	}
	cleaned := path.Clean(normalized)
	if cleaned != normalized || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", errors.New("invalid local storage key")
	}
	return cleaned, nil
}
