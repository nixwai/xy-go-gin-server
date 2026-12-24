package upload

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// DefaultLocalStorageDir is the working-directory-relative directory used when OSS is not configured.
const DefaultLocalStorageDir = "uploads"

// LocalStorage stores processed objects under a local filesystem root.
type LocalStorage struct {
	root string
}

// NewLocalStorage creates a local object store rooted at dir.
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

// Root returns the absolute filesystem root used by the store.
func (s *LocalStorage) Root() string {
	if s == nil {
		return ""
	}
	return s.root
}

// Put writes one object atomically and returns its normalized storage key.
func (s *LocalStorage) Put(ctx context.Context, key string, content []byte, _ string) (StoredObject, error) {
	if s == nil || s.root == "" {
		return StoredObject{}, errors.New("local storage is not initialized")
	}
	if err := ctx.Err(); err != nil {
		return StoredObject{}, err
	}
	if len(content) == 0 {
		return StoredObject{}, errors.New("local storage object is empty")
	}
	normalized, err := cleanLocalKey(key)
	if err != nil {
		return StoredObject{}, err
	}
	target := filepath.Join(s.root, filepath.FromSlash(normalized))
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return StoredObject{}, err
	}
	file, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return StoredObject{}, err
	}
	tempName := file.Name()
	defer func() {
		if tempName != "" {
			_ = os.Remove(tempName)
		}
	}()
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return StoredObject{}, err
	}
	if err := file.Chmod(0o640); err != nil {
		_ = file.Close()
		return StoredObject{}, err
	}
	if err := file.Close(); err != nil {
		return StoredObject{}, err
	}
	if err := os.Rename(tempName, target); err != nil {
		return StoredObject{}, err
	}
	tempName = ""
	return StoredObject{StorageKey: normalized}, nil
}

// Delete removes one object and treats an already absent object as deleted.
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

// FileServer serves only regular files below the local storage root.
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

// LocalFileServer returns a local file handler when local storage is active.
func (s *Service) LocalFileServer() http.Handler {
	if s == nil {
		return nil
	}
	local, ok := s.storage.(*LocalStorage)
	if !ok {
		return nil
	}
	return local.FileServer()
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
