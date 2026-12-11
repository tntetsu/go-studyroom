// Package moveseq は、カーソルを移動するエスケープシーケンスを作る2つの関数を比べる。
// 第21回の演習1の解答例。
//
// Sprintf は textbox パッケージの moveSeq と同じ作り方、Append は fmt を使わない作り方。
package moveseq

import (
	"fmt"
	"strconv"
)

// Sprintf は、カーソルを (x, y)（0から数える）に移動するエスケープシーケンスを fmt.Sprintf で作る。
func Sprintf(x, y int) string {
	return fmt.Sprintf("\x1b[%d;%dH", y+1, x+1)
}

// Append は Sprintf と同じ文字列を、strconv.AppendInt で作る。
// 書式の文字列を解釈しない分、速い。
func Append(x, y int) string {
	b := make([]byte, 0, 16) // "\x1b[" と2つの数と ";H" が、ふつうは収まる大きさ
	b = append(b, "\x1b["...)
	b = strconv.AppendInt(b, int64(y+1), 10) // Sprintf と同じく、int のまま +1 してから変換する
	b = append(b, ';')
	b = strconv.AppendInt(b, int64(x+1), 10)
	b = append(b, 'H')
	return string(b)
}
