// countdown は、「あと3秒」「あと2秒」…と1秒ごとに残り時間を表示し、最後に「時間切れ！」と表示する。
// 第8回の演習1の解答例。*textbox.TextBox を埋め込んだ型 CountdownBox を定義し、
// 一定の間隔で表示を更新するのに time.Ticker を使う。
package main

import (
	"fmt"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

// CountdownBox は残り時間を表示する領域。
type CountdownBox struct {
	*textbox.TextBox
}

// Run は、残り n 回を interval ごとに数えながら表示し、0 になったら「時間切れ！」と表示する。
// 表示し終えるまで戻らない。
func (cb *CountdownBox) Run(n int, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for i := n; i > 0; i-- {
		cb.Clear()
		cb.Puts(fmt.Sprintf("あと%d秒", i))
		<-ticker.C // 次の時刻まで待つ
	}
	cb.Clear()
	cb.Puts("時間切れ！")
}

func main() {
	textbox.Clear()
	cb := &CountdownBox{TextBox: textbox.New(3, 3, 20, 1)}
	cb.Run(3, time.Second)
	textbox.Move(0, 5)
}
