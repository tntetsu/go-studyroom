package main

import (
	"net/http/httptest"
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
