// containers は、スタックと集合にイテレータ（iter.Seq を返すメソッド）を付けて、
// range で回したり、slices・maps パッケージの関数に渡したりする。
//
// スタックと集合は generics/containers と同じもので、メソッド All と Backward を加えた。
// 範囲を決めずに値を作り続けるイテレータ（Fibonacci）も作り、break で止める。
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// Stack は、最後に積んだものから取り出す入れ物（スタック）。ゼロ値のまま使える。
type Stack[T any] struct {
	items []T
}

// Push は v を積む。
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop は最後に積んだ値を取り出して返す。空なら T のゼロ値と false を返す。
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	var zero T
	s.items[last] = zero // 取り出した位置に値を残さない。ポインタなどを入れたとき、ガベージコレクタが回収できるように
	s.items = s.items[:last]
	return v, true
}

// All は、積んだ順（下から上へ）に値を返すイテレータを返す。
func (s *Stack[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range s.items {
			if !yield(v) { // range の本体で break されると false が返る
				return
			}
		}
	}
}

// Backward は、取り出す順（上から下へ）に値を返すイテレータを返す。取り出しはしない。
func (s *Stack[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range slices.Backward(s.items) {
			if !yield(v) {
				return
			}
		}
	}
}

// Set は、同じ値を1つしか持たない入れ物（集合）。ゼロ値のまま使える。
type Set[T comparable] struct {
	m map[T]struct{}
}

// Add は v を加える。すでにあれば何もしない。
func (s *Set[T]) Add(v T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	s.m[v] = struct{}{}
}

// Has は v があれば true を返す。
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// All は、すべての要素を返すイテレータを返す。順序は決まっていない
// （マップの range の順序が決まっていないため）。
//
// s.m は、イテレータを回すときに読む。All を呼んだあとで Add した要素も返る。
// （maps.Keys(s.m) を返すと、All を呼んだ時点の s.m を覚えるので、
// ゼロ値の Set で All を呼んでから Add すると、加えた要素が返らない。）
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s.m {
			if !yield(v) {
				return
			}
		}
	}
}

// Fibonacci は、フィボナッチ数 0, 1, 1, 2, 3, 5, … を限りなく返すイテレータを返す。
// 終わりがないので、使う側が break で止める。
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func main() {
	var s Stack[string]
	for _, w := range []string{"range", "over", "func"} {
		s.Push(w)
	}
	// イテレータは range で回せる
	for w := range s.Backward() {
		fmt.Print(w, " ")
	}
	fmt.Println()
	// slices.Collect は、イテレータの値を集めてスライスにする
	fmt.Println("下から:", slices.Collect(s.All()))

	var set Set[string]
	for _, w := range []string{"go", "rust", "go", "zig", "rust"} {
		set.Add(w)
	}
	// 順序の決まっていないイテレータは、slices.Sorted で並べてから使う
	fmt.Println("集合:", slices.Sorted(set.All()))

	// 終わりのないイテレータは、break で止める
	for n := range Fibonacci() {
		if n > 50 {
			break
		}
		fmt.Print(n, " ")
	}
	fmt.Println()

	// 標準ライブラリのイテレータ：マップのキーを並べて回す
	scores := map[string]int{"alice": 80, "bob": 95, "carol": 72}
	for _, name := range slices.Sorted(maps.Keys(scores)) {
		fmt.Printf("%s=%d ", name, scores[name])
	}
	fmt.Println()
}
