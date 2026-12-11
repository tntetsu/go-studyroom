package main

import (
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	mux := newMux(fstest.MapFS{"fixed/hello.txt": {Data: []byte("hello")}})
	tests := []struct {
		method, path string
		code         int
		checkBody    bool // false なら本文は確かめない（エラーやリダイレクトの本文は net/http が決める）
		body         string
		location     string
	}{
		{"GET", "/J", 200, true, "こんにちは，世界！", ""},
		{"GET", "/E", 200, true, "Hello, World!", ""},
		{"GET", "/R/anything/here", 302, false, "", "/J"},
		{"GET", "/fixed/hello.txt", 200, true, "hello", ""},
		{"GET", "/hello/Gopher", 200, true, "こんにちは，Gopherさん！", ""},
		{"POST", "/J", 405, false, "", ""}, // GET だけを登録したので、他のメソッドは 405
		{"GET", "/unknown", 404, false, "", ""},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.code {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.code)
		}
		if body := rec.Body.String(); tt.checkBody && body != tt.body {
			t.Errorf("%s %s: body = %q, want %q", tt.method, tt.path, body, tt.body)
		}
		if loc := rec.Header().Get("Location"); loc != tt.location {
			t.Errorf("%s %s: Location = %q, want %q", tt.method, tt.path, loc, tt.location)
		}
	}
}
