// upper は、書き込まれた ASCII の英小文字を大文字にしてから、別の io.Writer に書く io.Writer を作る。
// 第13回の演習1の解答例。
package main

import (
	"fmt"
	"io"
	"os"
)

// UpperWriter は、書き込まれたバイト列のうち ASCII の英小文字（a〜z）を大文字にして w に書く。
// それ以外のバイトは変えない。
//
// 1バイトずつ変えるだけなので、書く前と後でバイト数は変わらない。そのため、
// UTF-8 の1文字が2回の Write に分かれて渡されても、そのまま正しく w に渡せる。
type UpperWriter struct {
	w io.Writer
}

// Write は p の英小文字を大文字にして w に書き、w が返したバイト数とエラーをそのまま返す。
// p そのものは書き換えない（io.Writer の決まり）ので、コピーを作ってから変える。
func (u UpperWriter) Write(p []byte) (int, error) {
	q := make([]byte, len(p))
	for i, b := range p {
		if 'a' <= b && b <= 'z' {
			b -= 'a' - 'A'
		}
		q[i] = b
	}
	return u.w.Write(q)
}

func main() {
	u := UpperWriter{w: os.Stdout}
	fmt.Fprintln(u, "hello, io.Writer!")
	fmt.Fprintf(u, "%d gophers と 日本語\n", 3)
}
