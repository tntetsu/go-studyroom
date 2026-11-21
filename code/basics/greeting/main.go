// greeting は、コマンドライン引数で指定した言語番号のあいさつを表示する。
//
// 使い方:
//
//	greeting 言語番号
//
// 言語番号は0（英語）、1（日本語）、2（エスペラント）のどれか。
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
	}
	return "", false
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "使い方: greeting 言語番号")
		os.Exit(2)
	}

	// strconv.Atoi は、変換した整数とエラーの2つを返す。
	lang, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "言語番号は整数で指定してください:", err)
		os.Exit(2)
	}

	// if の条件の前に初期化文を書ける。hello と ok は if と else の中だけで使える。
	if hello, ok := Greeting(lang); ok {
		fmt.Println(hello)
	} else {
		fmt.Printf("%d番の言語は知りません\n", lang)
	}
}
