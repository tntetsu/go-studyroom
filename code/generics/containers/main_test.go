package main

import "testing"

func TestStack(t *testing.T) {
	var s Stack[int]
	for i := range 3 {
		s.Push(i)
	}
	for want := 2; want >= 0; want-- {
		if got, ok := s.Pop(); !ok || got != want {
			t.Fatalf("Pop() = (%d, %v), want (%d, true)", got, ok, want)
		}
	}
	if got, ok := s.Pop(); ok || got != 0 {
		t.Errorf("空の Pop() = (%d, %v), want (0, false)", got, ok)
	}
}

func TestStackMap(t *testing.T) {
	var s Stack[int]
	s.Push(1)
	s.Push(2)
	m := s.Map(func(x int) string { return string(rune('a' + x)) })
	if got, _ := m.Pop(); got != "c" {
		t.Errorf("Map 後の Pop() = %q, want %q", got, "c")
	}
	if s.Len() != 2 {
		t.Errorf("Map で元のスタックが変わった: Len() = %d", s.Len())
	}
}

func TestSet(t *testing.T) {
	var s Set[string]
	if s.Has("a") {
		t.Error("ゼロ値の Set が a を持っている")
	}
	s.Add("a")
	s.Add("a")
	s.Add("b")
	if s.Len() != 2 || !s.Has("a") || !s.Has("b") || s.Has("c") {
		t.Errorf("Set の中身が違う: Len()=%d", s.Len())
	}
}

func TestSum(t *testing.T) {
	if got := Sum([]Score{80, 95}); got != 175 {
		t.Errorf("Sum = %d, want 175", got)
	}
	if got := Sum[float64](nil); got != 0 {
		t.Errorf("Sum(nil) = %v, want 0", got)
	}
}

// TestPopClearsSlot は、取り出した位置に値が残らない（ゼロ値になる）ことを確かめる。
func TestPopClearsSlot(t *testing.T) {
	var s Stack[*int]
	n := 1
	s.Push(&n)
	s.Pop()
	if rest := s.items[:1]; rest[0] != nil { // 長さを戻して、配列の中身を見る
		t.Error("取り出した位置にポインタが残っている")
	}
}
