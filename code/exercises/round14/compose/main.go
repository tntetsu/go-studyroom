// compose は、2つの関数をつないだ関数を作る Compose を使って、関数を組み合わせる。
// 第14回の演習1の解答例。
package main

import "fmt"

// Compose は、x を受け取って f(g(x)) を返す関数を作る。
// 返す関数リテラルは、引数の f と g を捕まえている（クロージャ）。
func Compose(f, g func(int) int) func(int) int {
	return func(x int) int { return f(g(x)) }
}

func main() {
	double := func(x int) int { return x * 2 }
	inc := func(x int) int { return x + 1 }
	fmt.Println(Compose(double, inc)(5)) // double(inc(5)) = 12
	fmt.Println(Compose(inc, double)(5)) // inc(double(5)) = 11
}
