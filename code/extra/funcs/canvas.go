package main

import "strings"

// 描画領域の大きさ
const (
	W = 40 // 幅
	H = 20 // 高さ
)

// Canvas は幅 W、高さ H の描画領域。座標 (x, y) に '*' を置ける。
//
// 端末に直接描くのではなく、文字の2次元配列に描き、String で文字列にしてから表示する。
// こうすると、端末がなくても描画結果をテストで確かめられる。
type Canvas struct {
	label string
	cells [H][W]bool // cells[y][x] が true なら '*'
}

// Clear は描画領域とラベルを消す。
func (c *Canvas) Clear() {
	*c = Canvas{}
}

// Label はラベル（1行目に表示する文字列）を設定する。
func (c *Canvas) Label(s string) {
	c.label = s
}

// Mark は (x, y) に '*' を置く。描画領域の外なら何もしない。
func (c *Canvas) Mark(x, y int) {
	if x < 0 || x >= W || y < 0 || y >= H {
		return
	}
	c.cells[y][x] = true
}

// Draw は関数 f が表す離散曲線 y = f(x) を描く。
// 引数 f の型 func(int) int は「int を受け取って int を返す関数」という型。
func (c *Canvas) Draw(f func(int) int) {
	for x := range W {
		c.Mark(x, f(x))
	}
}

// String は枠と目盛りを付けて、描画領域を文字列にする。
func (c *Canvas) String() string {
	var b strings.Builder
	border := "  " + strings.Repeat("-", W) + "\n"
	b.WriteString(c.label + "\n")
	b.WriteString(border)
	for y := H - 1; y >= 0; y-- { // 上の行ほど y が大きい
		b.WriteByte(byte('0' + y%10))
		b.WriteByte('|')
		for x := range W {
			if c.cells[y][x] {
				b.WriteByte('*')
			} else {
				b.WriteByte(' ')
			}
		}
		b.WriteString("|\n")
	}
	b.WriteString(border)
	b.WriteString("  ")
	for x := range W {
		b.WriteByte(byte('0' + x%10))
	}
	b.WriteByte('\n')
	return b.String()
}
