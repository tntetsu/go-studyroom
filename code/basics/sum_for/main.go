// sum_for は、配列とスライスの要素の合計を、for ループで求めて表示する。
package main

import "fmt"

// Sum はスライス a の要素の合計を返す。
//
// 配列は長さまで含めて型なので、[5]int を受け取る関数には [6]int を渡せない。
// 長さを問わず受け取るにはスライス []int にする。配列からは a[:] でスライスを作れる。
func Sum(a []int) int {
	sum := 0
	for i := 0; i < len(a); i++ {
		sum += a[i]
	}
	return sum
}

func main() {
	a := [5]int{5, 7, 9, 3, 1} // 配列
	fmt.Println("合計 =", Sum(a[:]))

	s := []int{5, 7, 9, 3, 1, 10} // スライス
	fmt.Println("合計 =", Sum(s))
}
