package main

import (
	"io"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	mux := newMux(fstest.MapFS{"fixed/hello.txt": {Data: []byte("hello")}})
	tests := []struct {
		method, path string
		code         int
		body         string
		location     string
	}{
		{"GET", "/J", 200, "こんにちは，世界！", ""},
		{"GET", "/E", 200, "Hello, World!", ""},
		{"GET", "/R/anything/here", 302, "", "/J"},
		{"GET", "/fixed/hello.txt", 200, "hello", ""},
		{"GET", "/hello/Gopher", 200, "こんにちは，Gopherさん！", ""},
		{"POST", "/J", 405, "", ""}, // GET だけを登録したので、他のメソッドは 405
		{"GET", "/unknown", 404, "", ""},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		res := rec.Result()
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode != tt.code {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, res.StatusCode, tt.code)
		}
		if tt.body != "" && string(body) != tt.body {
			t.Errorf("%s %s: body = %q, want %q", tt.method, tt.path, body, tt.body)
		}
		if loc := res.Header.Get("Location"); loc != tt.location {
			t.Errorf("%s %s: Location = %q, want %q", tt.method, tt.path, loc, tt.location)
		}
	}
}
