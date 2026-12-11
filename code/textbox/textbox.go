// Package textbox は、VT100 互換の端末の矩形領域に文字を表示するライブラリです。
//
// 特徴:
//
//   - 同じ Screen とその上の TextBox は、複数のゴルーチンから同時に使っても安全です。
//     Screen ごとにミューテックスを1つ持ち、出力とカーソル位置の更新をまとめて守ります。
//     ただし、別の Screen や、ほかのコードから同じ出力先へ書き込む場合は守れません。
//   - 出力先は io.Writer なので、テストでは bytes.Buffer に書けます。
//   - 文字の幅は、golang.org/x/text/width で簡易的に判定します（RuneWidth を参照）。
//   - Puts は領域の右端で折り返します。
//
// 座標は左上を原点 (0,0) とし、x が列、y が行です。
// VT100 のエスケープシーケンスに対応していない端末では、正しく表示されません。
package textbox

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"golang.org/x/text/width"
)

const esc = "\x1b"

// Screen は文字を表示する端末です。
// Screen とその上の TextBox のメソッドは、複数のゴルーチンから同時に呼んでも安全です。
// 守れるのはこの Screen を通した出力だけで、別の Screen などから同じ出力先へ
// 書き込む場合は守れません。
type Screen struct {
	mu sync.Mutex // w への出力と、この Screen 上の全 TextBox のカーソル位置を守る
	w  io.Writer
}

// NewScreen は w に出力する Screen を作ります。
func NewScreen(w io.Writer) *Screen {
	return &Screen{w: w}
}

// std は標準出力に出力する Screen です。パッケージ関数 Clear、New などが使います。
var std = NewScreen(os.Stdout)

// Std は標準出力に出力する Screen を返します。
func Std() *Screen { return std }

// write は s をまとめて1回で出力する。呼び出し側で s.mu を握っていること。
// 端末への出力エラーは、表示の途中で回復する手段がないため無視する。
func (s *Screen) write(str string) {
	_, _ = io.WriteString(s.w, str)
}

func moveSeq(x, y int) string {
	return fmt.Sprintf("%s[%d;%dH", esc, y+1, x+1)
}

// Clear は画面全体を消します。
func (s *Screen) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.write(esc + "[2J")
}

// Move はカーソルを画面の (x, y) に移動します。
func (s *Screen) Move(x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.write(moveSeq(x, y))
}

// HideCursor はカーソルを非表示にします。
func (s *Screen) HideCursor() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.write(esc + "[?25l")
}

// ShowCursor はカーソルを表示します。
func (s *Screen) ShowCursor() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.write(esc + "[?25h")
}

// Bell はベルを鳴らします（端末の設定によっては画面が点滅するだけのこともあります）。
func (s *Screen) Bell() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.write("\a")
}

// Clear は標準出力の画面全体を消します。
func Clear() { std.Clear() }

// Move は標準出力のカーソルを (x, y) に移動します。
func Move(x, y int) { std.Move(x, y) }

// TextBox は画面上の矩形領域です。領域内のカーソル位置を持ちます。
// New または Screen.NewBox で作ります。ゼロ値は出力先を持たないので使えません。
type TextBox struct {
	scr        *Screen
	x, y, w, h int // 画面上の位置と大きさ
	cx, cy     int // 領域内のカーソル位置（scr.mu で守られる）
}

// NewBox は、画面上の位置 (x, y) に幅 w 列、高さ h 行の TextBox を作ります。
// カーソルは領域の左上 (0, 0) に置かれます。w か h が1未満、または x か y が負なら panic します。
func (s *Screen) NewBox(x, y, w, h int) *TextBox {
	if x < 0 || y < 0 || w < 1 || h < 1 {
		panic(fmt.Sprintf("textbox: 不正な位置・大きさ (x=%d, y=%d, w=%d, h=%d)", x, y, w, h))
	}
	return &TextBox{scr: s, x: x, y: y, w: w, h: h}
}

// New は標準出力の画面に TextBox を作ります。引数は Screen.NewBox と同じです。
func New(x, y, w, h int) *TextBox { return std.NewBox(x, y, w, h) }

// Size は領域の幅と高さを返します。
func (tb *TextBox) Size() (w, h int) { return tb.w, tb.h }

// Clear は領域を空白で埋め、カーソルを (0, 0) に戻します。
func (tb *TextBox) Clear() {
	tb.scr.mu.Lock()
	defer tb.scr.mu.Unlock()
	var b strings.Builder
	blank := strings.Repeat(" ", tb.w)
	for i := range tb.h {
		b.WriteString(moveSeq(tb.x, tb.y+i))
		b.WriteString(blank)
	}
	tb.scr.write(b.String())
	tb.cx, tb.cy = 0, 0
}

// Move は領域内のカーソルを (x, y) に移動します。領域外の値は領域内に丸めます。
func (tb *TextBox) Move(x, y int) {
	tb.scr.mu.Lock()
	defer tb.scr.mu.Unlock()
	tb.cx = min(max(x, 0), tb.w-1)
	tb.cy = min(max(y, 0), tb.h-1)
}

// PutRune はカーソル位置に文字 r を表示し、カーソルを進めます。
func (tb *TextBox) PutRune(r rune) {
	tb.scr.mu.Lock()
	defer tb.scr.mu.Unlock()
	var b strings.Builder
	tb.put(&b, r)
	tb.scr.write(b.String())
}

// Puts はカーソル位置から文字列 str を表示し、カーソルを進めます。
// 領域の右端に来たら次の行の先頭へ、最後の行の右端に来たら先頭の行へ折り返します。
// 文字列全体を1回で出力するので、同じ Screen を使うほかのゴルーチンの出力が途中に割り込みません。
func (tb *TextBox) Puts(str string) {
	tb.scr.mu.Lock()
	defer tb.scr.mu.Unlock()
	var b strings.Builder
	for _, r := range str {
		tb.put(&b, r)
	}
	tb.scr.write(b.String())
}

// put は文字 r を表示するエスケープシーケンスと文字を b に書き、カーソルを進める。
// 呼び出し側で scr.mu を握っていること。
func (tb *TextBox) put(b *strings.Builder, r rune) {
	cw := RuneWidth(r)
	if cw > tb.w {
		r, cw = '?', 1 // 領域に収まらない幅の文字は ? で代用する
	}
	if tb.cx+cw > tb.w { // 行末に収まらなければ次の行へ
		tb.newline()
	}
	b.WriteString(moveSeq(tb.x+tb.cx, tb.y+tb.cy))
	b.WriteRune(r)
	tb.cx += cw
	if tb.cx >= tb.w {
		tb.newline()
	}
}

func (tb *TextBox) newline() {
	tb.cx = 0
	tb.cy = (tb.cy + 1) % tb.h
}

// RuneWidth は、文字 r を端末に表示したときの幅を、1 または 2 カラムとして簡易的に返します。
// 東アジアの文字幅で「全角」「広」とされる文字を2カラム、それ以外を1カラムとします。
// 「曖昧」とされる文字（○ や ギリシャ文字など）は端末の設定によって幅が変わるため、1カラムとみなします。
// 英数字と一般的な日本語を表示するためのもので、結合文字（単独では幅0）、制御文字、
// 複数の rune で1文字になる絵文字などは正しく扱いません。
func RuneWidth(r rune) int {
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	default:
		return 1
	}
}

// StringWidth は文字列 s を表示したときの幅を返します。
func StringWidth(s string) int {
	n := 0
	for _, r := range s {
		n += RuneWidth(r)
	}
	return n
}
