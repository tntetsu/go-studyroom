package main

import (
	"io"
	"runtime/pprof"
	"testing"
	"testing/synctest"
	"time"
)

// TestJudge は、問題文の表示中に入力を間違えても、judge が起動したゴルーチンが
// すべて終わることを確かめる。synctest.Test は、中で起動したゴルーチンが
// すべて終わるのを待ち、止まったまま進めないゴルーチンが残るとテストを失敗にする。
// 時刻は疑似的に進むので、5秒の表示も一瞬で終わる。
func TestJudge(t *testing.T) {
	tests := []struct {
		name         string
		show, typing time.Duration
	}{
		{"表示中に間違えた", 5 * time.Second, time.Second},
		{"表示を終えてから間違えた", time.Second, 5 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				if judge(t.Context(), tt.show, tt.typing) {
					t.Error("judge = true, want false")
				}
			})
		})
	}
}

// TestJudgeLeakyLeaks は、直す前の judgeLeaky では、表示中に入力を間違えると
// ゴルーチンが送信したまま残ることを、goroutineleak プロファイルで確かめる。
// （synctest.Test で judgeLeaky を動かすと、残ったゴルーチンのためにテストが失敗する。）
func TestJudgeLeakyLeaks(t *testing.T) {
	leaks := func() int {
		p := pprof.Lookup("goroutineleak")
		if err := p.WriteTo(io.Discard, 0); err != nil { // 書き出すときに検出される
			t.Fatal(err)
		}
		return p.Count()
	}
	before := leaks()
	judgeLeaky(20*time.Millisecond, time.Millisecond)
	time.Sleep(100 * time.Millisecond) // 表示のゴルーチンが送信を始めるまで待つ
	if after := leaks(); after != before+1 {
		t.Errorf("残ったゴルーチンの数 = %d, want %d", after, before+1)
	}
}
