package race

import (
	"fmt"
	"os"
	"sync"
	"testing"
)

const n = 100 // 同時に追加するゴルーチンの数

// TestLogConcurrent は、n 個のゴルーチンから同時に Add しても、
// n 個すべてが記録されることを確かめる（go test -race で実行する）。
func TestLogConcurrent(t *testing.T) {
	var l Log
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { l.Add(fmt.Sprint("メモ", i)) })
	}
	wg.Wait()
	if got := l.Len(); got != n {
		t.Errorf("Len() = %d, want %d", got, n)
	}
	if got := len(l.Lines()); got != n {
		t.Errorf("len(Lines()) = %d, want %d", got, n)
	}
}

// TestUnsafeLogConcurrent は、UnsafeLog を同時に使うとデータ競合になることを示す。
// わざと失敗するテストなので、環境変数 SHOW_RACE=1 を付けたときだけ実行する。
//
//	SHOW_RACE=1 go test -race -run Unsafe ./pitfalls/race
func TestUnsafeLogConcurrent(t *testing.T) {
	if os.Getenv("SHOW_RACE") != "1" {
		t.Skip("SHOW_RACE=1 のときだけ実行する")
	}
	var l UnsafeLog
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { l.Add(fmt.Sprint("メモ", i)) })
	}
	wg.Wait()
	if got := l.Len(); got != n {
		t.Errorf("Len() = %d, want %d", got, n)
	}
}
