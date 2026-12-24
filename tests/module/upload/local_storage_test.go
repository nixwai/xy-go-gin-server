package upload_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/upload"
)

func TestLocalStoragePutServeDeleteAndRejectTraversal(t *testing.T) {
	dir := t.TempDir()
	store, err := upload.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := "images/article/photo.png"
	content := []byte("processed-image")
	stored, err := store.Put(context.Background(), key, content, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if stored.StorageKey != key {
		t.Fatalf("storage key = %q, want %q", stored.StorageKey, key)
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(key)))
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != string(content) {
		t.Fatalf("stored content = %q", onDisk)
	}

	handler := store.FileServer()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+key, nil))
	if rec.Code != http.StatusOK || rec.Body.String() != string(content) {
		t.Fatalf("file response status=%d body=%q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/article/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("directory listing status=%d, want 404", rec.Code)
	}

	for _, invalid := range []string{"", "../escape.png", "images/../escape.png", "images//photo.png"} {
		if _, err := store.Put(context.Background(), invalid, content, "image/png"); err == nil {
			t.Fatalf("Put(%q) succeeded, want invalid key error", invalid)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "escape.png")); !os.IsNotExist(err) {
		t.Fatalf("traversal file unexpectedly exists: %v", err)
	}

	if err := store.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(key))); !os.IsNotExist(err) {
		t.Fatalf("deleted file still exists: %v", err)
	}
	if err := store.Delete(context.Background(), key); err != nil {
		t.Fatalf("idempotent delete failed: %v", err)
	}
}

func TestLocalStorageProvidesRelativePublicURLAndFileHandler(t *testing.T) {
	store, err := upload.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := upload.NewService(upload.Options{PublicBaseURL: "/"}, store, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := service.PublicURL("images/article/photo.png"); got != "/images/article/photo.png" {
		t.Fatalf("public URL = %q", got)
	}
	if service.LocalFileServer() == nil {
		t.Fatal("expected local file server")
	}
	memory, err := upload.NewService(upload.Options{}, upload.NewMemoryStorage(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if memory.LocalFileServer() != nil {
		t.Fatal("memory storage must not expose local file server")
	}
}
