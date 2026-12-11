package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestFileServer(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":      {Data: []byte("<h1>top</h1>")},
		"fixed/hello.txt": {Data: []byte("hello")},
		".env":            {Data: []byte("SECRET=1")},
		".git/config":     {Data: []byte("[core]")},
	}
	h := newHandler(fsys)
	tests := []struct {
		path string
		code int
	}{
		{"/", 200},
		{"/fixed/hello.txt", 200},
		{"/fixed/", 200}, // ディレクトリの一覧
		{"/.env", 404},
		{"/.git/config", 404},
		{"/nothing", 404},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", tt.path, nil))
		if rec.Code != tt.code {
			t.Errorf("GET %s = %d, want %d", tt.path, rec.Code, tt.code)
		}
	}
}

// TestSymlinkEscape は、公開するディレクトリの外を指すシンボリックリンクを
// たどらないことを確かめる（os.Root を使っているため）。
func TestSymlinkEscape(t *testing.T) {
	dir := t.TempDir()
	pub := filepath.Join(dir, "public")
	if err := os.Mkdir(pub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("秘密"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "secret.txt"), filepath.Join(pub, "link.txt")); err != nil {
		t.Skip("シンボリックリンクを作れない環境:", err) // Windows では権限が要ることがある
	}
	root, err := os.OpenRoot(pub)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	rec := httptest.NewRecorder()
	newHandler(root.FS()).ServeHTTP(rec, httptest.NewRequest("GET", "/link.txt", nil))
	if rec.Code == 200 {
		t.Errorf("ディレクトリの外のファイルが読めた: %q", rec.Body.String())
	}
}
