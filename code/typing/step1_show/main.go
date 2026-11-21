// step1_show は、textbox パッケージを使って画面に文字列を表示する。
//
// 自分のモジュールの中のパッケージは、go.mod に書いたモジュール名に続けて
// パッケージのディレクトリを書いて import する（相対パスの import は使えない）。
package main

import "github.com/tntetsu/go-studyroom/code/textbox"

func main() {
	textbox.Clear()

	t1 := textbox.New(3, 3, 70, 4)
	t1.Puts("The Go programming language is an open source project.")

	t2 := textbox.New(3, 8, 70, 4)
	t2.PutRune('X')
	t2.PutRune('ご')

	t3 := textbox.New(3, 13, 70, 4)
	t3.Puts("日本語も大丈夫")

	textbox.Move(0, 18) // 終了後のプロンプトが表示に重ならないよう、カーソルを下へ
}
