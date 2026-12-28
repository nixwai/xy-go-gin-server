package upload_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
)

// TestLocalStoragePutServeDeleteAndRejectTraversal 验证本地存储写入、提供、删除并拒绝路径穿越。
func TestLocalStoragePutServeDeleteAndRejectTraversal(t *testing.T) {
	dir := t.TempDir()
	store, err := upload.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	if store.Root() != dir {
		t.Fatalf("root = %q, want %q", store.Root(), dir)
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
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/"+key, nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD response status=%d body=%q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	rangeReq := httptest.NewRequest(http.MethodGet, "/"+key, nil)
	rangeReq.Header.Set("Range", "bytes=2-6")
	handler.ServeHTTP(rec, rangeReq)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != string(content[2:7]) {
		t.Fatalf("range response status=%d body=%q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/article/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("directory listing status=%d, want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/article", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("directory response status=%d, want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/"+key, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST response status=%d, want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/article/missing.png", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing file status=%d, want 404", rec.Code)
	}

	for _, invalid := range []string{"", ".", "..", "../escape.png", "images/../escape.png", "images//photo.png", "bad\x00key"} {
		if _, err := store.Put(context.Background(), invalid, content, "image/png"); err == nil {
			t.Fatalf("Put(%q) succeeded, want invalid key error", invalid)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "escape.png")); !os.IsNotExist(err) {
		t.Fatalf("traversal file unexpectedly exists: %v", err)
	}

	for _, key := range []string{"/images/leading.png", `images\windows.png`} {
		stored, err := store.Put(context.Background(), key, content, "image/png")
		if err != nil {
			t.Fatalf("Put(%q): %v", key, err)
		}
		if strings.HasPrefix(stored.StorageKey, "/") || strings.Contains(stored.StorageKey, `\`) {
			t.Fatalf("Put(%q) returned unclean key %q", key, stored.StorageKey)
		}
	}

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Put(canceled, "images/canceled.png", content, "image/png"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Put error = %v", err)
	}
	if _, err := store.Put(context.Background(), "images/empty.png", nil, "image/png"); err == nil {
		t.Fatal("empty Put succeeded")
	}
	if err := store.Delete(canceled, key); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Delete error = %v", err)
	}
	if err := store.Delete(context.Background(), "../escape.png"); err == nil {
		t.Fatal("traversal Delete succeeded")
	}

	nonEmptyDir := filepath.Join(dir, "images", "nonempty")
	if err := os.MkdirAll(nonEmptyDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nonEmptyDir, "child.txt"), content, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(context.Background(), "images/nonempty"); err == nil {
		t.Fatal("Delete of non-empty directory succeeded")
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

// TestLocalStorageRejectsSymlinkOutsideRoot 验证本地存储拒绝指向根目录外的符号链接。
func TestLocalStorageRejectsSymlinkOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := upload.NewLocalStorage(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "images"), 0o750); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "images", "link.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	rec := httptest.NewRecorder()
	store.FileServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/link.txt", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("symlink response status=%d, want 404", rec.Code)
	}
}

// TestLocalStorageConstructionAndErrorBranches 验证本地存储构造和错误分支。
func TestLocalStorageConstructionAndErrorBranches(t *testing.T) {
	t.Run("default directory", func(t *testing.T) {
		t.Chdir(t.TempDir())
		store, err := upload.NewLocalStorage("")
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Base(store.Root()) != upload.DefaultLocalStorageDir {
			t.Fatalf("default root = %q", store.Root())
		}
		info, err := os.Stat(store.Root())
		if err != nil || !info.IsDir() {
			t.Fatalf("default root stat: %v %+v", err, info)
		}
	})

	t.Run("file root rejected", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "not-a-directory")
		if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := upload.NewLocalStorage(file); err == nil {
			t.Fatal("NewLocalStorage accepted a regular file")
		}
	})

	t.Run("zero and nil stores", func(t *testing.T) {
		var nilStore *upload.LocalStorage
		if nilStore.Root() != "" || nilStore.FileServer() != nil {
			t.Fatal("nil store should have empty root and nil file server")
		}
		if _, err := nilStore.Put(context.Background(), "images/a.png", []byte("x"), "image/png"); err == nil {
			t.Fatal("nil store Put succeeded")
		}
		if err := nilStore.Delete(context.Background(), "images/a.png"); err == nil {
			t.Fatal("nil store Delete succeeded")
		}
		zero := &upload.LocalStorage{}
		if zero.Root() != "" || zero.FileServer() != nil {
			t.Fatal("zero store should have empty root and nil file server")
		}
		if _, err := zero.Put(context.Background(), "images/a.png", []byte("x"), "image/png"); err == nil {
			t.Fatal("zero store Put succeeded")
		}
		if err := zero.Delete(context.Background(), "images/a.png"); err == nil {
			t.Fatal("zero store Delete succeeded")
		}
	})

	t.Run("put fails when root becomes a file", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "uploads")
		store, err := upload.NewLocalStorage(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(root); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(root, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Put(context.Background(), "images/a.png", []byte("x"), "image/png"); err == nil {
			t.Fatal("Put succeeded with file root")
		}
	})

	t.Run("put fails when target is a directory", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "uploads")
		store, err := upload.NewLocalStorage(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "images", "blocked.png"), 0o750); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Put(context.Background(), "images/blocked.png", []byte("x"), "image/png"); err == nil {
			t.Fatal("Put succeeded when target is a directory")
		}
	})
	t.Run("file server fails when root disappears", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "uploads")
		store, err := upload.NewLocalStorage(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(root); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		store.FileServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/a.png", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("missing root status=%d, want 404", rec.Code)
		}
	})
}

// TestLocalStorageProvidesRelativePublicURLAndFileHandler 验证本地存储提供相对公开 URL 和文件处理器。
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
	var nilService *upload.Service
	if nilService.LocalFileServer() != nil {
		t.Fatal("nil service must not expose local file server")
	}
	memory, err := upload.NewService(upload.Options{}, upload.NewMemoryStorage(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if memory.LocalFileServer() != nil {
		t.Fatal("memory storage must not expose local file server")
	}
}

// TestCleanFilenameUsesJavaScriptUTF16Slice 验证 CleanFilename 使用 JavaScript UTF-16 截断。
func TestCleanFilenameUsesJavaScriptUTF16Slice(t *testing.T) {
	emoji := "\U0001F600"
	exact := strings.Repeat(emoji, 127) + "a"
	if got := upload.CleanFilename("folder/" + exact + "\x01"); got != exact {
		t.Fatalf("exact 255 UTF-16 units changed: got %q want %q", got, exact)
	}
	over := upload.CleanFilename(strings.Repeat(emoji, 128))
	if got := ginext.UTF16Length(over); got != 255 {
		t.Fatalf("over-limit filename UTF-16 units=%d, want 255", got)
	}
	if !strings.HasPrefix(over, strings.Repeat(emoji, 127)) {
		t.Fatalf("over-limit filename prefix lost: %q", over)
	}
	if got := upload.CleanFilename(`C:\tmp\\photo` + "\x01" + `a.png`); got != "photoa.png" {
		t.Fatalf("clean filename path/control handling changed: %q", got)
	}
}
