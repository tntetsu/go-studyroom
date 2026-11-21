// maxindex は、スライスの最大値とその位置を表示する。
// 第2回の演習3の解答例。
package main

import "fmt"

// MaxIndex は a の最大値と、その最初の位置を返す。a が空なら ok が false になる。
func MaxIndex(a []int) (maxValue, index int, ok bool) {
	if len(a) == 0 {
		return 0, 0, false
	}
	for i, e := range a {
		if i == 0 || e > maxValue {
			maxValue, index = e, i
		}
	}
	return maxValue, index, true
}

func main() {
	if m, i, ok := MaxIndex([]int{5, 7, 9, 3, 9}); ok {
		fmt.Printf("最大値は%d、位置は%d（0から数える）\n", m, i)
	}
}
