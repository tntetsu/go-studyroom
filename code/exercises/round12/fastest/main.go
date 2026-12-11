// fastest は、いくつかの処理を同時に始め、最初に終わった処理の番号を表示する。
// 第12回の演習2の解答例。
//
// 結果を受け取るのは最初の1つだけなので、バッファなしのチャネルにすると、
// 2番目以降の処理は送信したまま永久に止まる（ゴルーチンリーク）。
// チャネルのバッファを処理の数だけ用意すれば、受け取る相手がいなくても
// 送信は止まらず、すべてのゴルーチンが終わる。
package main

import (
	"fmt"
	"time"
)

// fastest は、処理 i に durations[i] だけかかるとして、すべての処理を同時に始め、
// 最初に終わった処理の番号を返す。durations が空なら -1 を返す。
func fastest(durations []time.Duration) int {
	if len(durations) == 0 {
		return -1
	}
	done := make(chan int, len(durations)) // 全員が送信しても止まらない大きさ
	for i, d := range durations {
		go func() {
			time.Sleep(d) // 処理をしているつもり
			done <- i
		}()
	}
	return <-done
}

func main() {
	i := fastest([]time.Duration{300 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond})
	fmt.Println("最初に終わったのは処理", i)
}
