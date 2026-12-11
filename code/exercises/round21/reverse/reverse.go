// Package reverse は、文字列を逆順にする関数 Reverse を提供する。
// 第21回の演習2の解答例。
package reverse

// Reverse は s の文字（rune）を逆順にした文字列を返す。
//
// バイト単位で逆順にすると、日本語のように複数のバイトからなる文字が壊れる。
// ファジングで、そのことを確かめられる（reverse_test.go）。
//
// s が UTF-8 として正しくないときは、正しくないバイトは置換文字 U+FFFD になる
// （[]rune への変換がそうするため）。
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
