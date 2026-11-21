// slice_append は、append でスライスに要素を足すと長さ（len）と容量（cap）が
// どう変わるかと、同じ配列を共有するスライスがどう振る舞うかを表示する。
package main

import "fmt"

// Squares は 0, 1, 4, 9, ... と、0から n-1 までの2乗を並べたスライスを返す。
func Squares(n int) []int {
	// 長さ0、容量 n で作っておくと、append の途中で配列を作り直さずに済む。
	s := make([]int, 0, n)
	for i := range n {
		s = append(s, i*i)
	}
	return s
}

// showGrowth は、append のたびに len と cap を表示する。
func showGrowth() {
	var s []int // nil スライス。len も cap も0
	for i := range 10 {
		s = append(s, i)
		fmt.Printf("len=%2d cap=%2d\n", len(s), cap(s))
	}
}

// showSharing は、スライスの一部を取り出したスライスが、元と同じ配列を指すことを示す。
func showSharing() {
	a := []int{0, 1, 2, 3, 4}
	b := a[1:3] // a[1] と a[2]。新しい配列は作られない
	fmt.Println("b =", b, "len =", len(b), "cap =", cap(b))

	b[0] = 100 // a[1] も変わる
	fmt.Println("a =", a)

	b = append(b, 200) // 容量に余裕があるので、a[3] の場所に書かれる
	fmt.Println("a =", a, "b =", b)

	c := a[1:3:3] // 3つ目の数で容量を2に制限する
	c = append(c, 300)
	fmt.Println("a =", a, "c =", c) // 新しい配列に書かれるので、a は変わらない
}

func main() {
	fmt.Println(Squares(5))
	showGrowth()
	showSharing()
}
