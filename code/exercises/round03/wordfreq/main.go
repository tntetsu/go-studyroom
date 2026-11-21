// wordfreq は、英文の中の単語を、出現回数の多い順に表示する。回数が同じなら辞書順にする。
// 第3回の演習1の解答例。
package main

import (
	"cmp"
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
		counts[w]++
	}
	return counts
}

// ByCount は counts のキーを、値の大きい順に並べて返す。値が同じなら辞書順にする。
func ByCount(counts map[string]int) []string {
	return slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c // 回数の多いほうを先に
		}
		return cmp.Compare(a, b) // 回数が同じなら辞書順
	})
}

func main() {
	counts := WordCount(text)
	for _, w := range ByCount(counts) {
		fmt.Printf("%-6s %d\n", w, counts[w])
	}
}
