// sayhello_if は、言語番号0、1、2のあいさつと、知らない番号3を渡したときの問い返しを表示する。
// あいさつは、if 文で選ぶ。
package main

import "fmt"

// SayHello は言語番号 lang に応じたあいさつを返す。
// 0: 英語、1: 日本語、2: エスペラント。それ以外は問い返す。
func SayHello(lang int) string {
	// どの if も return で終わるので、else は書かない。
	if lang == 0 {
		return "Hello, World!"
	}
	if lang == 1 {
		return "こんにちは、世界。"
	}
	if lang == 2 {
		return "Bonan tagon"
	}
	return "何語で言えばいいの？"
}

func main() {
	// 文字列をそのまま表示するなら Println を使う。fmt.Printf(SayHello(0)+"\n") のように
	// 書式文字列に変数を渡すと、「%」を含むときに表示が崩れるため、go vet が警告する。
	fmt.Println(SayHello(0))
	fmt.Println(SayHello(1))
	fmt.Println(SayHello(2))
	fmt.Println(SayHello(3))
}
