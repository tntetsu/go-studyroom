// reverse は、スライスの要素をその場で逆順に並べ替えて表示する。
// 第2回の演習2の解答例。
package main

import "fmt"

// Reverse は a の要素を逆順に並べ替える。新しいスライスは作らず、a そのものを書き換える。
// スライスは元の配列を共有するので、呼び出した側のスライスの要素も入れ替わる。
// （標準ライブラリにも、同じことをする slices.Reverse がある。）
func Reverse(a []int) {
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
}

func main() {
	a := []int{5, 7, 9, 3, 1}
	Reverse(a)
	fmt.Println(a)
}
