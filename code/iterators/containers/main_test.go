package main

import (
	"slices"
	"testing"
)

func TestStackIterators(t *testing.T) {
	var s Stack[int]
	for i := range 4 {
		s.Push(i)
	}
	if got, want := slices.Collect(s.All()), []int{0, 1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("All = %v, want %v", got, want)
	}
	if got, want := slices.Collect(s.Backward()), []int{3, 2, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("Backward = %v, want %v", got, want)
	}
	// 途中で break しても、イテレータが yield を呼び続けて panic しないこと
	n := 0
	for range s.All() {
		n++
		if n == 2 {
			break
		}
	}
	if n != 2 {
		t.Errorf("break までの回数 = %d, want 2", n)
	}
	// イテレータは取り出さないので、スタックの中身はそのまま
	if v, _ := s.Pop(); v != 3 {
		t.Errorf("Pop() = %d, want 3", v)
	}
}

func TestSetAll(t *testing.T) {
	var s Set[string]
	if got := slices.Collect(s.All()); len(got) != 0 {
		t.Errorf("ゼロ値の Set の All = %v, want 空", got)
	}
	for _, w := range []string{"b", "a", "b"} {
		s.Add(w)
	}
	if got, want := slices.Sorted(s.All()), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("Sorted(All) = %v, want %v", got, want)
	}
}

func TestFibonacci(t *testing.T) {
	var got []int
	for n := range Fibonacci() {
		if len(got) == 10 {
			break
		}
		got = append(got, n)
	}
	if want := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}; !slices.Equal(got, want) {
		t.Errorf("Fibonacci = %v, want %v", got, want)
	}
}

// TestSetAllIsLazy は、All を呼んだあとで加えた要素も、回すときに返ることを確かめる。
func TestSetAllIsLazy(t *testing.T) {
	var s Set[string] // ゼロ値のまま All を呼ぶ
	seq := s.All()
	s.Add("new")
	if got := slices.Collect(seq); !slices.Equal(got, []string{"new"}) {
		t.Errorf("Collect(seq) = %v, want [new]", got)
	}
}
