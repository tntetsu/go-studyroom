// deferpanic は、defer で登録した関数が実行される順序と、
// panic を recover で受け止めてエラーに変える様子を表示する。
package main

import "fmt"

// countdown は、defer で登録した関数が、関数から戻るときに登録と逆の順に実行されることを示す。
func countdown() {
	for i := range 3 {
		defer fmt.Println("defer", i) // 引数の i は、defer を実行した時点で評価される
	}
	fmt.Println("countdown の終わり")
}

// Try は f を呼ぶ。f が panic したら、その値をエラーにして返す。
//
// recover は、defer で登録した関数の中で呼んだときだけ panic を受け止める。
// 戻り値に名前 err を付けているのは、defer の関数の中から戻り値を書き換えるため。
func Try(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	f()
	return nil
}

func main() {
	countdown()

	err := Try(func() {
		var a []int
		fmt.Println(a[3]) // 範囲外の添字は panic になる
	})
	fmt.Println("Try の結果:", err)

	err = Try(func() { fmt.Println("panic しない関数") })
	fmt.Println("Try の結果:", err)
}
