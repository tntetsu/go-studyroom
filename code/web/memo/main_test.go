package main

import (
	"context"
	"fmt"
	"io"
	"net"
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

// TestValidationKeepsInput は、入力に誤りがあったとき、入力した値をフォームに残すことを確かめる。
// 残す値も html/template でエスケープされる。
func TestValidationKeepsInput(t *testing.T) {
	a, _ := newTestApp(t)
	rec := postMemo(a.routes(), "", "書きかけの<b>本文</b>")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if want := `maxlength="2000">書きかけの&lt;b&gt;本文&lt;/b&gt;</textarea>`; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("入力した本文が残っていない（またはエスケープされていない）:\n%s", rec.Body.String())
	}
}

// TestCrossOrigin は、ほかのサイトのページから送られた POST を拒否することを確かめる。
// ブラウザは、どのサイトのページから送ったリクエストかを Sec-Fetch-Site ヘッダで知らせる。
func TestCrossOrigin(t *testing.T) {
	a, _ := newTestApp(t)
	h := a.routes()
	for _, tt := range []struct {
		site string
		code int
	}{
		{"same-origin", http.StatusSeeOther}, // 同じオリジン（スキーム、ホスト、ポートが同じ）のページから
		{"none", http.StatusSeeOther},        // 利用者がアドレス欄に入力したなど、ページからではない
		{"same-site", http.StatusForbidden},  // 同じサイトだが、オリジンが違うページから
		{"cross-site", http.StatusForbidden}, // ほかのサイトのページから
		{"", http.StatusSeeOther},            // ヘッダなし（curl などブラウザ以外）
	} {
		form := url.Values{"title": {"CSRF"}}
		req := httptest.NewRequest("POST", "/memo", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if tt.site != "" {
			req.Header.Set("Sec-Fetch-Site", tt.site)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tt.code {
			t.Errorf("Sec-Fetch-Site=%q: status = %d, want %d", tt.site, rec.Code, tt.code)
		}
	}
	if n := len(a.store.List()); n != 3 {
		t.Errorf("保存されたメモ = %d 件, want 3", n)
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
			// http.PostForm は 303 のリダイレクトをたどるので、成功すれば一覧の 200 が返る
			res, err := http.PostForm(srv.URL+"/memo", form)
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Errorf("POST /memo: status = %d", res.StatusCode)
			}
		})
		wg.Go(func() {
			res, err := http.Get(srv.URL + "/")
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Errorf("GET /: status = %d", res.StatusCode)
			}
		})
	}
	wg.Wait()

	// 数だけでなく、送ったメモが1件ずつ、重複も欠けもなく保存されたことを確かめる
	seen := make(map[string]int)
	for _, m := range a.store.List() {
		seen[m.Title]++
	}
	for i := range n {
		if title := fmt.Sprintf("メモ%d", i); seen[title] != 1 {
			t.Errorf("%s の件数 = %d, want 1", title, seen[title])
		}
	}
	if got := len(seen); got != n {
		t.Errorf("メモの種類 = %d, want %d", got, n)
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

// TestServeWaitsForRequests は、ctx がキャンセルされても、serve が処理中のリクエストの
// 終わりを待ってから戻ることを確かめる。
func TestServeWaitsForRequests(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(entered) // ハンドラに入った
		<-release      // 時間のかかる処理のつもり
		fmt.Fprint(w, "done")
	})}
	ln, err := net.Listen("tcp", "localhost:0") // 空いているポート
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- serve(ctx, srv, ln, 5*time.Second) }()

	type response struct {
		body string
		err  error
	}
	got := make(chan response, 1)
	go func() {
		res, err := http.Get("http://" + ln.Addr().String() + "/")
		if err != nil {
			got <- response{err: err}
			return
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		got <- response{string(b), err}
	}()

	<-entered
	cancel() // Ctrl-C を押したのと同じ
	select {
	case err := <-served:
		t.Fatalf("処理中のリクエストがあるのに serve が戻った: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release) // リクエストの処理を終わらせる

	if err := <-served; err != nil {
		t.Errorf("serve = %v, want nil", err)
	}
	if r := <-got; r.err != nil || r.body != "done" {
		t.Errorf("レスポンス = %q, %v; 最後まで返るはず", r.body, r.err)
	}
}
