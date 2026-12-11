package main

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestHelloHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/golang", nil)
	rec := httptest.NewRecorder()
	helloHandler(rec, req)

	if got, want := rec.Body.String(), "こんにちは，世界！ golang"; got != want {
		t.Errorf("本文 = %q, want %q", got, want)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}

// TestHandlersRunConcurrently は、同時に届いたリクエストのハンドラが、
// 別々のゴルーチンで同時に実行されることを確かめる。
//
// ハンドラは、n 個のリクエストがすべてハンドラに入るまで待ってから返事をする。
// ハンドラが1つずつ順に呼ばれるのなら、最初のハンドラが待ったままになり、
// 2つ目のハンドラは呼ばれないので、期限までにそろわずテストは失敗する。
func TestHandlersRunConcurrently(t *testing.T) {
	const n = 3
	var arrived sync.WaitGroup
	arrived.Add(n)
	release := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived.Done() // ハンドラに入った
		<-release      // 全員がそろうまで待つ
		helloHandler(w, r)
	})
	srv := httptest.NewServer(h) // 空いているポートで本物のサーバを起動する
	defer srv.Close()

	var clients sync.WaitGroup
	for range n {
		clients.Go(func() {
			res, err := http.Get(srv.URL + "/golang")
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
		})
	}

	allIn := make(chan struct{})
	go func() {
		arrived.Wait()
		close(allIn)
	}()
	select {
	case <-allIn:
		// n 個のハンドラが同時に実行されている
	case <-time.After(5 * time.Second):
		t.Error("5秒たっても、すべてのリクエストがハンドラに入らなかった")
	}
	close(release)
	clients.Wait()
}
