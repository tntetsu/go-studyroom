package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

func TestCenter(t *testing.T) {
	tests := []struct {
		s    string
		want string // 最初の文字を表示する位置へ移動するシーケンス
	}{
		// 幅10、高さ3の領域。真ん中の行は1行目（画面の2行目）
		{"Go言語", "\x1b[2;3HG"},         // 幅6なので左に2カラム空ける
		{"abcd", "\x1b[2;4Ha"},         // 幅4なので左に3カラム空ける
		{"0123456789AB", "\x1b[2;1H0"}, // 幅より長いときは左端から
	}
	for _, tt := range tests {
		var buf bytes.Buffer
		tb := textbox.NewScreen(&buf).NewBox(0, 0, 10, 3)
		Center(tb, tt.s)
		if got := buf.String(); !strings.HasPrefix(got, tt.want) {
			t.Errorf("Center(%q) の出力 = %q, want %q で始まる", tt.s, got, tt.want)
		}
	}
}
