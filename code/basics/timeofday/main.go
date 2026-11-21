// timeofday は、7時、12時、20時のそれぞれに合った日本語のあいさつを表示する。
package main

import "fmt"

// TimeOfDay は時刻 hour に合った日本語のあいさつを返す。
// hour には0〜23の整数が渡されるものとし、範囲は調べない。
func TimeOfDay(hour int) string {
	// switch の後ろの式を省くと、条件が true になる最初の case が選ばれる。
	switch {
	case hour < 10:
		return "おはようございます"
	case hour < 18:
		return "こんにちは"
	default:
		return "こんばんは"
	}
}

func main() {
	for _, hour := range []int{7, 12, 20} {
		fmt.Printf("%d時: %s\n", hour, TimeOfDay(hour))
	}
}
