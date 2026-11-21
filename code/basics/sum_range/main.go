// sum_range は、スライスの要素の合計を、range を使った for ループで求めて表示する。
package main

import "fmt"

// Sum はスライス a の要素の合計を返す。
// range はインデックスと要素の組を順に返す。インデックスが不要なら _ で捨てる。
func Sum(a []int) int {
	sum := 0
	for _, e := range a {
		sum += e
	}
	return sum
}

func main() {
	a := []int{5, 7, 9, 3, 1}
	fmt.Println("合計 =", Sum(a))
}
