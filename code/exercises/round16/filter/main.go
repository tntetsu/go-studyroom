// filter は、イテレータから条件に合う値だけを取り出すイテレータを作る関数 Filter を使う。
// 第16回の演習1の解答例。
package main

import (
	"fmt"
	"iter"
	"slices"
)

// Filter は、seq の値のうち keep が true を返すものだけを返すイテレータを返す。
// 使う側が途中で break したら（yield が false を返したら）、seq を回すのもやめる。
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	even := func(n int) bool { return n%2 == 0 }
	fmt.Println(slices.Collect(Filter(slices.Values(nums), even)))
}
