// jsonapi は、メモの一覧を JSON で返す Web サーバ。
// 第19回の演習1の解答例。
//
//	GET /api/memos  メモの一覧を JSON の配列で返す。メモがなければ []
//
// 起動して curl localhost:8080/api/memos でアクセスする。
package main

import (
	"encoding/json/v2"
	"flag"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"
)

// Memo は1件のメモ。
type Memo struct {
	Title string    `json:"title"`
	Body  string    `json:"body"`
	Date  time.Time `json:"date"`
}

// Store はメモの一覧を保持する。メソッドは複数のゴルーチンから同時に呼んでよい。
type Store struct {
	mu    sync.RWMutex
	memos []Memo
}

// Add はメモを加える。
func (s *Store) Add(m Memo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.memos = append(s.memos, m)
}

// List はメモの一覧のコピーを返す。
func (s *Store) List() []Memo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.memos)
}

// memosHandler は、store のメモの一覧を JSON で返すハンドラを返す。
func memosHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// v2 は nil のスライスを [] にするので、メモがなくても null にならない
		if err := json.MarshalWrite(w, store.List()); err != nil {
			log.Println("JSON の書き出しに失敗:", err)
		}
	}
}

func main() {
	addr := flag.String("addr", "localhost:8080", "待ち受けるアドレス")
	flag.Parse()

	store := &Store{}
	store.Add(Memo{Title: "買い物", Body: "牛乳", Date: time.Now()})
	mux := http.NewServeMux()
	mux.Handle("GET /api/memos", memosHandler(store))
	log.Printf("http://%s/api/memos で待ち受けます", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
