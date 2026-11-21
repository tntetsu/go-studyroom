// charcount は、日本語の文の中の文字ごとの出現回数を、最初に出てきた順に表示する。
package main

import "fmt"

const text = "すもももももももものうち"

// CharCount は s の文字（rune）ごとの出現回数と、文字が最初に出てきた順の並びを返す。
// マップには順序がないので、出てきた順はスライスで覚えておく。
func CharCount(s string) (counts map[rune]int, order []rune) {
	counts = make(map[rune]int)
	for _, r := range s {
		if _, ok := counts[r]; !ok { // まだキーがない文字なら、出てきた順に加える
			order = append(order, r)
		}
		counts[r]++
	}
	return counts, order
}

func main() {
	counts, order := CharCount(text)
	for _, r := range order {
		fmt.Printf("%c: %d\n", r, counts[r])
	}
}
