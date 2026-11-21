// minmax は、スライスの要素の最小値と最大値を表示する。
package main

import "fmt"

// MinMax はスライス a の要素の最小値と最大値を返す。
// a が空のときは、最小値も最大値もないので ok が false になる。
//
// 戻り値の名前 lo と hi は、どちらが最小値かを示すためのもの。
// min と max にすると、組み込み関数の min と max が使えなくなる。
func MinMax(a []int) (lo, hi int, ok bool) {
	if len(a) == 0 {
		return 0, 0, false
	}
	lo, hi = a[0], a[0]
	for _, e := range a[1:] {
		lo = min(lo, e)
		hi = max(hi, e)
	}
	return lo, hi, true
}

func main() {
	a := []int{5, 7, 9, 3, 1}
	if lo, hi, ok := MinMax(a); ok {
		fmt.Println("最小 =", lo, "最大 =", hi)
	}

	if _, _, ok := MinMax(nil); !ok {
		fmt.Println("空のスライスには最小値も最大値もない")
	}

	// 組み込み関数の min と max は、引数をいくつでも並べられる。
	fmt.Println(min(3, 1, 2), max(2.5, 1.0))
}
