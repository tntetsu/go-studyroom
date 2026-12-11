// closures は、クロージャが変数そのものを捕まえることと、
// Go 1.22 で変わったループ変数の扱いを、表示して確かめる。
package main

import "fmt"

// counter は、呼ぶたびに1ずつ増えた数を返す関数を作る。
// 返す関数リテラルは、counter のローカル変数 n を捕まえている（クロージャ）。
// counter から戻ったあとも、n は返した関数から使える。counter を呼ぶたびに別の n ができる。
func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	// 1. 関数ごとに別の変数を持つ
	c1 := counter()
	c2 := counter()
	fmt.Println("c1:", c1(), c1(), c1())
	fmt.Println("c2:", c2())

	// 2. 捕まえるのは値ではなく変数そのもの
	x := 1
	show := func() int { return x * 10 }
	x = 2 // show を作ったあとで x を変える
	fmt.Println("show:", show())

	// 3. ループ変数は繰り返しごとに新しい変数（Go 1.22 から）
	var fs []func() int
	for i := range 3 {
		fs = append(fs, func() int { return i })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}
