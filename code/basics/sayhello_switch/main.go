// sayhello_switch は、言語番号0、1、2のあいさつと、知らない番号100を渡したときの問い返しを表示する。
// あいさつは、switch 文で選ぶ。
package main

import "fmt"

// SayHello は言語番号 lang に応じたあいさつを返す。
// Go の switch は C と違い、case の最後で自動的に抜ける（break は不要）。
func SayHello(lang int) string {
	switch lang {
	case 0:
		return "Hello, World!"
	case 1:
		return "こんにちは、世界。"
	case 2:
		return "Bonan tagon"
	default:
		return "何語で言えばいいの？"
	}
}

func main() {
	for _, lang := range []int{0, 1, 2, 100} {
		fmt.Println(SayHello(lang))
	}
}
