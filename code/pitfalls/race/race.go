// Package race は、複数のゴルーチンから同じスライスに追加する記録帳を2つ定義する。
//
// UnsafeLog は何も守らないので、同時に使うとデータ競合になる。
// Log は sync.Mutex で守るので、同時に使っても安全。
// Web サーバのハンドラは、リクエストごとに別のゴルーチンで呼ばれるので、
// ハンドラが共有するデータは Log のように守る必要がある。
package race

import (
	"slices"
	"sync"
)

// UnsafeLog は文字列を追加順に記録する。複数のゴルーチンから同時に使ってはいけない。
type UnsafeLog struct {
	lines []string
}

// Add は s を追加する。
func (l *UnsafeLog) Add(s string) {
	l.lines = append(l.lines, s) // 読む（l.lines）→ 追加する → 書く、が1つの操作ではない
}

// Len は記録した数を返す。
func (l *UnsafeLog) Len() int { return len(l.lines) }

// Log は文字列を追加順に記録する。複数のゴルーチンから同時に使っても安全。
// ゼロ値のまま使える。
type Log struct {
	mu    sync.Mutex // lines を守る
	lines []string
}

// Add は s を追加する。
func (l *Log) Add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, s)
}

// Len は記録した数を返す。
func (l *Log) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.lines)
}

// Lines は記録した文字列のコピーを返す。
// 中のスライスをそのまま返すと、ロックの外から読み書きされてしまうので、コピーを返す。
func (l *Log) Lines() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.lines)
}
