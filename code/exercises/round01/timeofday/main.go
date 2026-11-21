// timeofday は、7時、12時、20時のそれぞれに合った日本語のあいさつを表示する。
// 第1回の演習2の解答例で、TimeOfDay を switch ではなく if で書いたもの。
package main

import "fmt"

// TimeOfDay は時刻 hour に合った日本語のあいさつを返す。
// hour には0〜23の整数が渡されるものとし、範囲は調べない。
func TimeOfDay(hour int) string {
	// どの if も return で終わるので、else は書かない。
	if hour < 10 {
		return "おはようございます"
	}
	if hour < 18 {
		return "こんにちは"
	}
	return "こんばんは"
}

func main() {
	for _, hour := range []int{7, 12, 20} {
		fmt.Printf("%d時: %s\n", hour, TimeOfDay(hour))
	}
}
