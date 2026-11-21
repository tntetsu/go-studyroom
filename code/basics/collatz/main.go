// collatz は、コラッツの問題で、数が1になるまでの手順の回数を表示する。
//
// 偶数なら2で割り、奇数なら3倍して1を足す。これを繰り返すと、
// どの正の整数から始めてもいずれ1になると予想されている（証明はされていない）。
package main

import "fmt"

// Steps は n から始めて1になるまでの手順の回数を返す。n が1以下なら0を返す。
// 小さな正の整数で使うことを想定している。大きな n では、3*n + 1 が int の範囲を超えることがある。
func Steps(n int) int {
	count := 0
	for n > 1 { // 条件だけを書いた for は、C の while と同じ
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
		count++
	}
	return count
}

func main() {
	for _, n := range []int{6, 7, 27} {
		fmt.Printf("%dは%d回で1になる\n", n, Steps(n))
	}

	// 条件を省いた for は無限ループになる。break で抜ける。
	n := 1
	for {
		if Steps(n) >= 100 {
			break
		}
		n++
	}
	fmt.Printf("100回以上かかる最小の数は%d\n", n)
}
