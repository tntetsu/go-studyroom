package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// TestFastest は、最初に終わった処理の番号が返ることと、
// 残りのゴルーチンが送信で止まらずに終わることを確かめる。
//
// synctest.Test は、テストの関数から戻ったあと、中で起動したゴルーチンが残っていて、
// しかもそれが（眠っているだけでも）バブルの外から起こされることのない状態なら、
// デッドロックとして失敗する。そこで、すべての処理が終わる時刻まで待ってから戻る。
// チャネルにバッファがないと、そのとき2番目以降のゴルーチンが送信で止まったまま残るので、
// テストは失敗する。
func TestFastest(t *testing.T) {
	tests := []struct {
		durations []time.Duration
		want      int
	}{
		{[]time.Duration{3 * time.Second, time.Second, 2 * time.Second}, 1},
		{[]time.Duration{time.Second}, 0},
		{nil, -1},
	}
	for _, tt := range tests {
		synctest.Test(t, func(t *testing.T) {
			if got := fastest(tt.durations); got != tt.want {
				t.Errorf("fastest(%v) = %d, want %d", tt.durations, got, tt.want)
			}
			time.Sleep(time.Minute) // どの処理よりも長く待ち、すべてのゴルーチンが終わるようにする
		})
	}
}
