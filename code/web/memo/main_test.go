package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestApp(t *testing.T) (*app, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "memo.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	fixed := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)
	return &app{store: store, now: func() time.Time { return fixed }}, path
}

func postMemo(h http.Handler, title, body string) *httptest.ResponseRecorder {
	form := url.Values{"title": {title}, "body": {body}}
	req := httptest.NewRequest("POST", "/memo", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func getList(h http.Handler) string {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	b, _ := io.ReadAll(rec.Result().Body)
	return string(b)
}

func TestAddAndList(t *testing.T) {
	a, _ := newTestApp(t)
	h := a.routes()
	rec := postMemo(h, "買い物", "牛乳\r\n卵")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("POST /memo = %d, Location = %q", rec.Code, rec.Header().Get("Location"))
	}
	page := getList(h)
	for _, want := range []string{"タイトル：買い物", "日時：2026-11-21 10:00:00", "<div class=\"body\">牛乳\n卵</div>"} {
		if !strings.Contains(page, want) {
			t.Errorf("一覧に %q がない:\n%s", want, page)
		}
	}
}

func TestEscape(t *testing.T) {
	a, _ := newTestApp(t)
	h := a.routes()
	postMemo(h, "<b>title</b>", "<script>alert(1)</script>")
	page := getList(h)
	if strings.Contains(page, "<script>alert") || strings.Contains(page, "<b>title") {
		t.Fatalf("エスケープされていない:\n%s", page)
	}
}

func TestValidation(t *testing.T) {
	a, _ := newTestApp(t)
	h := a.routes()
	tests := []struct{ title, body string }{
		{"", "本文"},
		{"  ", "本文"},
		{"改行\nあり", ""},
		{strings.Repeat("長", maxTitle+1), ""},
		{"本文が長い", strings.Repeat("x", maxBody+1)},
	}
	for _, tt := range tests {
		if rec := postMemo(h, tt.title, tt.body); rec.Code != http.StatusBadRequest {
			t.Errorf("title=%q: status = %d, want 400", tt.title, rec.Code)
		}
	}
	if n := len(a.store.List()); n != 0 {
		t.Errorf("不正なメモが %d 件保存された", n)
	}
}

func TestRoutes(t *testing.T) {
	a, _ := newTestApp(t)
	h := a.routes()
	for _, tt := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/", 200},
		{"GET", "/quit", 404}, // URL でサーバを止める仕組みはない
		{"GET", "/memo", 405},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.code {
			t.Errorf("%s %s = %d, want %d", tt.method, tt.path, rec.Code, tt.code)
		}
	}
}

// TestConcurrentRequests は、同時に多数のリクエストが来てもメモが失われず、
// データ競合も起きないことを確かめる（go test -race で実行する）。
func TestConcurrentRequests(t *testing.T) {
	a, path := newTestApp(t)
	srv := httptest.NewServer(a.routes())
	defer srv.Close()

	const n = 50
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			form := url.Values{"title": {fmt.Sprintf("メモ%d", i)}}
			res, err := http.PostForm(srv.URL+"/memo", form)
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
		})
		wg.Go(func() {
			res, err := http.Get(srv.URL + "/")
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
		})
	}
	wg.Wait()

	if got := len(a.store.List()); got != n {
		t.Errorf("メモの数 = %d, want %d", got, n)
	}
	// ファイルから読み直しても同じ数だけある
	reloaded, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reloaded.List()); got != n {
		t.Errorf("読み直したメモの数 = %d, want %d", got, n)
	}
}
