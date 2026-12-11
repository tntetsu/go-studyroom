package main

import (
	"net/http/httptest"
	"testing"
)

func TestAdd(t *testing.T) {
	mux := newMux()
	tests := []struct {
		method, path string
		code         int
		body         string // 200 のときだけ確かめる
	}{
		{"GET", "/add/2/3", 200, "5"},
		{"GET", "/add/-10/4", 200, "-6"},
		{"GET", "/add/2/x", 400, ""},   // ハンドラが呼ばれ、ハンドラが 400 を返す
		{"GET", "/add/2", 404, ""},     // パターンに合わないので、ハンドラは呼ばれない
		{"GET", "/add/1/2/3", 404, ""}, // {b} は1つの要素だけに合う
		{"POST", "/add/2/3", 405, ""},  // GET だけを登録したので、ハンドラは呼ばれない
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.code {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.code)
		}
		if body := rec.Body.String(); tt.code == 200 && body != tt.body {
			t.Errorf("%s %s: body = %q, want %q", tt.method, tt.path, body, tt.body)
		}
	}
}
