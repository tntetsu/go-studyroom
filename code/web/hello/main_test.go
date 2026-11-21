package main

import (
	"io"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/golang", nil)
	rec := httptest.NewRecorder()
	helloHandler(rec, req)

	body, _ := io.ReadAll(rec.Result().Body)
	if got, want := string(body), "こんにちは，世界！ golang"; got != want {
		t.Errorf("本文 = %q, want %q", got, want)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}
