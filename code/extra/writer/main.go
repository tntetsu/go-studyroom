// writer は、io.Writer を自分で実装した型 LineCounter を作り、
// 標準ライブラリの関数と組み合わせて、文章を表示しながら行数を数える。
//
// LineCounter は Write メソッドを持つので io.Writer を満たし、
// String メソッドを持つので fmt.Stringer も満たす。
// どちらも「実装します」とは書いていない。
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// LineCounter は、書き込まれたバイト列の中の改行の数を数える io.Writer。
// ゼロ値のまま使える。
type LineCounter struct {
	lines int
}

// Write は p の中の改行を数える。io.Writer の決まりどおり、
// 書き込んだバイト数（ここでは常に len(p)）とエラーを返す。
func (c *LineCounter) Write(p []byte) (int, error) {
	c.lines += bytes.Count(p, []byte("\n"))
	return len(p), nil
}

// String は数えた行数を文字列にする。fmt.Println などで表示するときに使われる。
func (c *LineCounter) String() string {
	return fmt.Sprintf("%d行", c.lines)
}

const text = `Go のインターフェースは、メソッドの集まりです。
メソッドがそろっていれば、宣言しなくても満たされます。
小さなインターフェースを組み合わせて使います。
`

func main() {
	var c LineCounter
	// io.MultiWriter は、書き込まれた内容を、渡したすべての io.Writer に書く io.Writer を返す。
	w := io.MultiWriter(os.Stdout, &c)
	// io.Copy は io.Reader から読んで io.Writer に書く。どちらも具体的な型を知らない。
	if _, err := io.Copy(w, strings.NewReader(text)); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
	fmt.Println("行数:", &c) // *LineCounter は fmt.Stringer なので String の結果が表示される
}
