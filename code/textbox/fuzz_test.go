package textbox

import (
	"io"
	"testing"
	"unicode/utf8"
)

// FuzzStringWidth は、どんな文字列でも、StringWidth が rune の数以上、その2倍以下であり、
// UTF-8 として正しい2つの文字列をつないだ幅が、それぞれの幅の和になることを確かめる。
// 前者は、このパッケージが各 rune の幅を1か2として扱う（RuneWidth）ことによる。
// 一般の Unicode の文字には、幅0の結合文字などもある。
//
// UTF-8 として正しくない文字列どうしでは、和にならないことがある。たとえば "\xd6" と "\x82" は
// どちらも不完全なバイト列で、それぞれ幅1（置換文字）と数えるが、つなぐと1文字の "ւ"（幅1）になる。
// これはファジングで見つかった反例で、testdata/fuzz/FuzzStringWidth に残してある。
func FuzzStringWidth(f *testing.F) {
	for _, s := range []string{"", "Go", "Go言語", "ｱｲｳ", "\xff"} {
		f.Add(s, "あ") // シード（最初に試す入力）
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		wa, wb := StringWidth(a), StringWidth(b)
		n := utf8.RuneCountInString(a)
		if wa < n || wa > 2*n {
			t.Errorf("StringWidth(%q) = %d, 文字数 %d", a, wa, n)
		}
		if !utf8.ValidString(a) || !utf8.ValidString(b) {
			return
		}
		if w := StringWidth(a + b); w != wa+wb {
			t.Errorf("StringWidth(%q) = %d, want %d + %d", a+b, w, wa, wb)
		}
	})
}

// FuzzPuts は、どんな文字列と領域の幅でも、Puts が panic せず、
// カーソルが領域の中に収まっていることを確かめる。TextBox は、右端まで書いたら次の行へ、
// 最後の行の右端まで書いたら先頭の行へ折り返し、書いたあとのカーソルも領域の中に置く設計なので、
// 「行末の直後」（cx == w）のような領域の外の位置になることはない。
func FuzzPuts(f *testing.F) {
	f.Add("Go言語", 4, 2)
	f.Add("あいう", 1, 1) // 2カラムの文字が入らない幅
	f.Fuzz(func(t *testing.T, s string, w, h int) {
		w, h = 1+int(uint(w)%80), 1+int(uint(h)%5) // 1〜80列、1〜5行にする（負の数も uint にして割る）
		tb := NewScreen(io.Discard).NewBox(0, 0, w, h)
		tb.Puts(s)
		if tb.cx < 0 || tb.cx >= w || tb.cy < 0 || tb.cy >= h {
			t.Errorf("Puts(%q) のあと、カーソル (%d, %d) が %d×%d の領域の外", s, tb.cx, tb.cy, w, h)
		}
	})
}
