package textbox

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

func TestRuneWidth(t *testing.T) {
	tests := []struct {
		r    rune
		want int
	}{
		{'a', 1}, {'ｱ', 1}, {'あ', 2}, {'漢', 2}, {'Ａ', 2}, {'．', 2},
	}
	for _, tt := range tests {
		if got := RuneWidth(tt.r); got != tt.want {
			t.Errorf("RuneWidth(%q) = %d, want %d", tt.r, got, tt.want)
		}
	}
	if got := StringWidth("Go言語"); got != 6 {
		t.Errorf("StringWidth(\"Go言語\") = %d, want 6", got)
	}
}

func TestPuts(t *testing.T) {
	var buf bytes.Buffer
	scr := NewScreen(&buf)
	tb := scr.NewBox(2, 3, 4, 2) // 画面の (2,3) から幅4、高さ2

	tb.Puts("ab")
	// 位置は1始まりで「行;列」の順。(2,3) は ESC[4;3H になる。
	want := "\x1b[4;3Ha\x1b[4;4Hb"
	if got := buf.String(); got != want {
		t.Fatalf("Puts(\"ab\") の出力 = %q, want %q", got, want)
	}

	buf.Reset()
	tb.Puts("あい") // 「あ」は残り2カラムに収まる。「い」は次の行へ
	want = "\x1b[4;5Hあ\x1b[5;3Hい"
	if got := buf.String(); got != want {
		t.Fatalf("Puts(\"あい\") の出力 = %q, want %q", got, want)
	}
}

func TestPutsWrapsToTop(t *testing.T) {
	var buf bytes.Buffer
	tb := NewScreen(&buf).NewBox(0, 0, 2, 2)
	tb.Puts("abcde") // 4文字で領域が埋まり、5文字目は先頭に戻る
	if got, want := buf.String(), "\x1b[1;1Ha\x1b[1;2Hb\x1b[2;1Hc\x1b[2;2Hd\x1b[1;1He"; got != want {
		t.Fatalf("出力 = %q, want %q", got, want)
	}
}

func TestClear(t *testing.T) {
	var buf bytes.Buffer
	tb := NewScreen(&buf).NewBox(1, 1, 3, 2)
	tb.Puts("x")
	buf.Reset()
	tb.Clear()
	if got, want := buf.String(), "\x1b[2;2H   \x1b[3;2H   "; got != want {
		t.Fatalf("Clear の出力 = %q, want %q", got, want)
	}
	buf.Reset()
	tb.Puts("y") // カーソルは (0,0) に戻っている
	if got, want := buf.String(), "\x1b[2;2Hy"; got != want {
		t.Fatalf("Clear 後の出力 = %q, want %q", got, want)
	}
}

func TestNewBoxPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("幅0の NewBox が panic しなかった")
		}
	}()
	NewScreen(&bytes.Buffer{}).NewBox(0, 0, 0, 1)
}

// TestConcurrentUse は、複数のゴルーチンから同じ Screen と TextBox を使っても
// 出力が混ざらず、データ競合も起きないことを確かめる（go test -race で実行する）。
func TestConcurrentUse(t *testing.T) {
	var buf bytes.Buffer
	scr := NewScreen(&buf)
	shared := scr.NewBox(0, 0, 10, 3)
	var wg sync.WaitGroup
	for i := range 8 {
		own := scr.NewBox(0, 4+i, 10, 1)
		wg.Go(func() {
			for range 100 {
				own.Puts("ゴルーチン")
				shared.Puts("共有")
				scr.Bell()
			}
		})
	}
	wg.Wait()
	// 「ゴルーチン」のどの文字も、直前に自分の位置へ移動するシーケンスが付いているはず。
	// 他のゴルーチンの出力が割り込んでいれば、文字の並びが崩れる。
	if n := strings.Count(buf.String(), "\a"); n != 800 {
		t.Errorf("ベルの数 = %d, want 800", n)
	}
	if strings.Contains(buf.String(), "ゴ共") || strings.Contains(buf.String(), "共ゴ") {
		t.Error("出力が混ざっている")
	}
}
