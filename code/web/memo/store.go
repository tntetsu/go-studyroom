package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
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

// Store はメモの一覧を保持し、追加するたびに JSON ファイルへ保存する。
//
// net/http はリクエストごとに別のゴルーチンでハンドラを呼ぶ。そのため、
// 複数のリクエストが同時に Store を読み書きすることがある。
// Store のメソッドはミューテックスで守っているので、同時に呼んでも安全。
type Store struct {
	mu    sync.RWMutex // memos を守る。読むだけなら複数のゴルーチンが同時に持てる
	path  string
	memos []Memo // 新しい順
}

// OpenStore は path のファイルからメモを読み込む。ファイルがなければ空の Store を返す。
func OpenStore(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.memos); err != nil {
		return nil, err
	}
	return s, nil
}

// List はメモの一覧を新しい順に返す。返したスライスを変更しても Store には影響しない。
func (s *Store) List() []Memo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.memos)
}

// Add はメモを先頭に追加し、ファイルに保存する。保存に失敗したら追加を取り消す。
func (s *Store) Add(m Memo) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	memos := append([]Memo{m}, s.memos...)
	if err := save(s.path, memos); err != nil {
		return err
	}
	s.memos = memos
	return nil
}

// save は memos を path に保存する。
// 一時ファイルに書いてから名前を変えるので、書き込みの途中で止まっても
// 元のファイルが壊れない。ただし os.Rename のドキュメントにあるとおり、
// Unix 以外の OS では、名前の変更そのものは不可分な（途中の状態が見えない）操作ではない。
func save(path string, memos []Memo) error {
	data, err := json.Marshal(memos, jsontext.WithIndent("  ")) // 人が読めるように字下げする
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".memo-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // 名前を変えたあとは何もしない（ファイルがないので失敗するだけ）
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
