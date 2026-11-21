// palindrome は、いくつかの文字列が回文（前から読んでも後ろから読んでも同じ）かどうかを表示する。
// 第3回の演習3の解答例。結合文字（「か」と濁点など）は考えない。
package main

import "fmt"

// IsPalindrome は s が回文なら true を返す。rune 単位で比べるので、日本語も扱える。
func IsPalindrome(s string) bool {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}
	return true
}

func main() {
	for _, s := range []string{"しんぶんし", "Go言語", "level"} {
		fmt.Println(s, IsPalindrome(s))
	}
}
