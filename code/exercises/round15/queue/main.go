// queue は、最初に入れたものから取り出す入れ物（キュー）を、型パラメータを使って作る。
// 第15回の演習1の解答例。
package main

import "fmt"

// Queue は、最初に入れたものから取り出す入れ物。ゼロ値のまま使える。
type Queue[T any] struct {
	items []T
}

// Push は v を最後に入れる。
func (q *Queue[T]) Push(v T) { q.items = append(q.items, v) }

// Pop は最初に入れた値を取り出して返す。空なら T のゼロ値と false を返す。
func (q *Queue[T]) Pop() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	v := q.items[0]
	var zero T
	q.items[0] = zero // 取り出した位置に値を残さない。ポインタなどを入れたとき、ガベージコレクタが回収できるように
	q.items = q.items[1:]
	// 先頭を切り詰めても、元の配列は append で新しい配列に移るまで残る。
	// 大量に出し入れするキューなら、配列を使い回す作り（リングバッファ）を考える。
	return v, true
}

// Len は入っている値の数を返す。
func (q *Queue[T]) Len() int { return len(q.items) }

func main() {
	var q Queue[string]
	q.Push("一")
	q.Push("二")
	q.Push("三")
	for q.Len() > 0 {
		v, _ := q.Pop()
		fmt.Print(v, " ")
	}
	fmt.Println()
}
