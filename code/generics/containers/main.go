// containers は、型パラメータを使ったスタックと集合（ジェネリクス）を作り、
// 同じスタックを any（空インターフェース）で書いた場合と比べる。
//
// 型パラメータを持つ型（Stack[T]、Set[T]）、制約（any、comparable、独自の Number）、
// 型推論、Go 1.27 で入ったジェネリックメソッド（Stack.Map）を使う。
package main

import "fmt"

// Stack は、最後に積んだものから取り出す入れ物（スタック）。
// T は要素の型を表す型パラメータで、any はどんな型でもよいという制約。
// ゼロ値のまま使える。
type Stack[T any] struct {
	items []T
}

// Push は v を積む。
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop は最後に積んだ値を取り出して返す。空なら T のゼロ値と false を返す。
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T // T が何の型でも、その型のゼロ値になる
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	var zero T
	s.items[last] = zero // 取り出した位置に値を残さない。ポインタなどを入れたとき、ガベージコレクタが回収できるように
	s.items = s.items[:last]
	return v, true
}

// Len は積んである値の数を返す。
func (s *Stack[T]) Len() int { return len(s.items) }

// Map は、積んである値のそれぞれに f を適用した結果を、同じ順に積んだ新しいスタックを返す。
// メソッドが自分の型パラメータ U を持つ（ジェネリックメソッド、Go 1.27 から）。
func (s *Stack[T]) Map[U any](f func(T) U) *Stack[U] {
	r := &Stack[U]{}
	for _, v := range s.items {
		r.Push(f(v))
	}
	return r
}

// Set は、同じ値を1つしか持たない入れ物（集合）。
// マップのキーにするので、要素の型は == で比べられなければならない（comparable 制約）。
// ゼロ値のまま使える。
type Set[T comparable] struct {
	m map[T]struct{}
}

// Add は v を加える。すでにあれば何もしない。
func (s *Set[T]) Add(v T) {
	if s.m == nil {
		s.m = make(map[T]struct{}) // nil のマップには書き込めないので、最初に作る
	}
	s.m[v] = struct{}{}
}

// Has は v があれば true を返す。
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Len は要素の数を返す。
func (s *Set[T]) Len() int { return len(s.m) }

// Number は、足し算ができる数の型を表す制約。
// ~int は「もとの型（underlying type）が int の型すべて」を表す。
type Number interface {
	~int | ~int64 | ~float64
}

// Sum は xs の合計を返す。T は Number を満たす型ならどれでもよい。
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Score は得点。もとの型が int なので Number を満たす。
type Score int

// AnyStack は、型パラメータを使わずに、any で何でも積めるようにしたスタック。
// 取り出した値を使うには、型アサーションで元の型に戻す必要がある。
type AnyStack struct {
	items []any
}

// Push は v を積む。
func (s *AnyStack) Push(v any) { s.items = append(s.items, v) }

// Pop は最後に積んだ値を取り出して返す。空なら nil と false を返す。
func (s *AnyStack) Pop() (any, bool) {
	if len(s.items) == 0 {
		return nil, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items[last] = nil // 取り出した位置に値を残さない
	s.items = s.items[:last]
	return v, true
}

func main() {
	// 型パラメータを指定してスタックを作る
	var words Stack[string]
	words.Push("Go")
	words.Push("ジェネリクス")
	lengths := words.Map(func(s string) int { return len([]rune(s)) }) // U は int と推論される
	for words.Len() > 0 {
		w, _ := words.Pop()
		n, _ := lengths.Pop()
		fmt.Printf("%s（%d文字）\n", w, n)
	}
	if _, ok := words.Pop(); !ok {
		fmt.Println("空のスタックからは取り出せない")
	}

	// 集合
	var seen Set[rune]
	for _, r := range "とうきょうと" { // 6文字だが、と と う が2回ずつ出てくる
		seen.Add(r)
	}
	fmt.Println("文字の種類:", seen.Len(), "き がある:", seen.Has('き'), "か がある:", seen.Has('か'))

	// 制約と型推論。Sum[int] と書かなくても、引数から T が決まる
	fmt.Println("合計:", Sum([]int{1, 2, 3}), Sum([]float64{0.5, 0.25}), Sum([]Score{80, 95}))

	// any で書いたスタック。何でも積めてしまい、取り出すと型アサーションが要る
	var a AnyStack
	a.Push(1)
	a.Push("二")
	for {
		v, ok := a.Pop()
		if !ok {
			break
		}
		if n, ok := v.(int); ok {
			fmt.Println("int:", n+1)
		} else {
			fmt.Printf("int ではない: %v (%T)\n", v, v)
		}
	}
}
