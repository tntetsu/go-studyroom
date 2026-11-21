// greeting は、コマンドライン引数で指定した言語番号のあいさつを表示する。
// 第1回の演習1の解答例で、言語番号3（フランス語）を加えたもの。
//
// 使い方:
//
//	greeting 言語番号
package main

import (
	"fmt"
	"os"
	"strconv"
)

// Greeting は言語番号 lang のあいさつを返す。
// 知らない番号のときは、2つ目の戻り値が false になる。
func Greeting(lang int) (string, bool) {
	switch lang {
	case 0:
		return "Hello, World!", true
	case 1:
		return "こんにちは、世界。", true
	case 2:
		return "Bonan tagon", true
	case 3:
		return "Bonjour le monde", true
	}
	return "", false
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "使い方: greeting 言語番号")
		os.Exit(2)
	}
	lang, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "言語番号は整数で指定してください:", err)
		os.Exit(2)
	}
	if hello, ok := Greeting(lang); ok {
		fmt.Println(hello)
	} else {
		fmt.Printf("%d番の言語は知りません\n", lang)
	}
}
