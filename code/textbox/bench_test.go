package textbox

import (
	"io"
	"strings"
	"testing"
)

// ベンチマークの入力。英数字だけの文と、日本語の文。
var benchInputs = []struct {
	name string
	s    string
}{
	{"ascii", strings.Repeat("The Go programming language. ", 10)},
	{"japanese", strings.Repeat("Go言語は、Googleが開発したプログラミング言語です。", 5)},
}

func BenchmarkStringWidth(b *testing.B) {
	for _, in := range benchInputs {
		b.Run(in.name, func(b *testing.B) {
			for b.Loop() { // Go 1.24 以降。b.Loop の外の準備は計測に含まれない
				StringWidth(in.s)
			}
		})
	}
}

func BenchmarkPuts(b *testing.B) {
	for _, in := range benchInputs {
		b.Run(in.name, func(b *testing.B) {
			tb := NewScreen(io.Discard).NewBox(0, 0, 70, 10) // 出力は捨てる
			for b.Loop() {
				tb.Puts(in.s)
			}
		})
	}
}
