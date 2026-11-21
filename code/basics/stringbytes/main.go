// stringbytes は、文字列 "Go言語" を例に、バイト数と rune 数の違い、
// 各文字の位置と符号位置、文字単位で逆順にした文字列を表示する。
package main

import (
	"fmt"
	"unicode/utf8"
)

// Reverse は s の文字（rune）の並びを逆順にした文字列を返す。
// バイト単位で逆順にすると、2バイト以上の文字が壊れる。
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	s := "Go言語"
	fmt.Println("バイト数:", len(s))
	fmt.Println("rune数:", utf8.RuneCountInString(s))
	fmt.Println("バイト列:", []byte(s))
	fmt.Println("s[2]:", s[2]) // 添字で取り出すのは文字ではなくバイト

	// string の range は、バイトではなく文字（rune）ごとに進む。
	// i はその文字が始まるバイトの位置。
	for i, r := range s {
		fmt.Printf("%d: %c %U\n", i, r, r)
	}

	fmt.Println("逆順:", Reverse(s))
}
