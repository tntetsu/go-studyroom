// wordcount は、英文の中の単語ごとの出現回数を、単語の辞書順に表示する。
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const text = "Go is simple. Simple code is easy to read, and easy code is fast to write."

// WordCount は text を空白で区切った単語ごとに、出現回数を数えて返す。
// 大文字と小文字は区別せず、単語の前後の句読点は取り除く。
func WordCount(text string) map[string]int {
	counts := make(map[string]int)
	for w := range strings.FieldsSeq(text) {
		w = strings.ToLower(strings.Trim(w, ".,!?"))
		if w == "" {
			continue
		}
		counts[w]++ // まだない単語なら、ゼロ値の0に1を足すことになる
	}
	return counts
}

func main() {
	counts := WordCount(text)

	// マップを range でたどる順序は決まっていないので、キーを並べ替えてから表示する。
	// maps.Keys でキーを取り出し、slices.Sorted で並べ替えたスライスにする。
	for _, w := range slices.Sorted(maps.Keys(counts)) {
		fmt.Printf("%-6s %d\n", w, counts[w])
	}

	if _, ok := counts["java"]; !ok {
		fmt.Println("java は出てこない")
	}
}
