package main

import (
	"os"
	"strings"
	"testing"
)

// TestDrawMatchesLegacyFigure は、y = x/3 の描画結果が
// legacy/a2.md（この演習の元になったページ）に載っている図と同じになることを確かめる。
func TestDrawMatchesLegacyFigure(t *testing.T) {
	md, err := os.ReadFile("../../../legacy/a2.md")
	if err != nil {
		t.Skip("legacy/a2.md が読めないので省略:", err)
	}
	// 図は「y = x/3」の行の次の ```text ブロック
	s := strings.ReplaceAll(string(md), "\r\n", "\n") // Windows の改行でも比べられるように
	_, after, ok := strings.Cut(s, "y = x/3\n\n```text\n")
	if !ok {
		t.Fatal("legacy/a2.md の図が見つからない")
	}
	fig, _, ok := strings.Cut(after, "```")
	if !ok {
		t.Fatal("legacy/a2.md の図の終わりが見つからない")
	}

	var c Canvas
	c.Label("y = x/3")
	c.Draw(func(x int) int { return x / 3 })
	got := strings.SplitN(c.String(), "\n", 2)[1] // ラベルの行を除く

	if got != fig {
		t.Errorf("描画結果が legacy/a2.md の図と違う\n--- got ---\n%s--- want ---\n%s", got, fig)
	}
}

func TestIntegerFormulas(t *testing.T) {
	cs := curves()
	byLabel := map[string]func(int) int{}
	for _, c := range cs {
		byLabel[c.label] = c.f
	}
	// 整数で計算した結果が、数学的な値の切り捨てと一致することを確かめる
	for x := range W {
		fx := float64(x)
		if got, want := byLabel["y = x^2/20-x/2+4"](x), int(fx*fx/20-fx/2+4+1e-9); got != want {
			t.Errorf("x=%d: 放物線 = %d, want %d", x, got, want)
		}
	}
	if got := byLabel["y = x/4"](39); got != 9 {
		t.Errorf("y = x/4 (x=39) = %d, want 9", got)
	}
	if got := byLabel["y = x/2"](39); got != 19 {
		t.Errorf("y = x/2 (x=39) = %d, want 19", got)
	}
}

func TestMarkOutside(t *testing.T) {
	var c Canvas
	c.Mark(-1, 0)
	c.Mark(W, 0)
	c.Mark(0, H)
	if strings.Contains(c.String(), "*") {
		t.Error("領域外の点が描かれた")
	}
}
