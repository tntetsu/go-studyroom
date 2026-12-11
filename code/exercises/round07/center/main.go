// center は、textbox の領域の中央に文字列を表示する。
// 第7回の演習1の解答例。textbox パッケージの公開された関数とメソッドだけを使う。
package main

import "github.com/tntetsu/go-studyroom/code/textbox"

// Center は、tb の真ん中の行に、s を左右の中央にそろえて表示する。
// s が領域の幅より長いときは、左端から表示する（右端で次の行へ折り返す）。
func Center(tb *textbox.TextBox, s string) {
	w, h := tb.Size()
	x := max((w-textbox.StringWidth(s))/2, 0)
	tb.Move(x, h/2)
	tb.Puts(s)
}

func main() {
	textbox.Clear()
	Center(textbox.New(3, 3, 40, 3), "Go言語の勉強部屋")
	Center(textbox.New(3, 7, 40, 3), "Hello, World!")
	textbox.Move(0, 11)
}
