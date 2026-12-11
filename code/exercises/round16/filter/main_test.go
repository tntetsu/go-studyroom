package main

import (
	"iter"
	"slices"
	"testing"
)

func TestFilter(t *testing.T) {
	words := []string{"go", "rust", "c", "zig"}
	short := func(s string) bool { return len(s) <= 2 }
	if got, want := slices.Collect(Filter(slices.Values(words), short)), []string{"go", "c"}; !slices.Equal(got, want) {
		t.Errorf("Filter = %v, want %v", got, want)
	}
}

// TestFilterStopsEarly は、使う側が break したら、元のイテレータを回すのもやめることを確かめる。
func TestFilterStopsEarly(t *testing.T) {
	pulled := 0
	var naturals iter.Seq[int] = func(yield func(int) bool) {
		for n := 1; ; n++ { // 終わりのないイテレータ
			pulled++
			if !yield(n) {
				return
			}
		}
	}
	for n := range Filter(naturals, func(n int) bool { return n%3 == 0 }) {
		if n == 6 {
			break
		}
	}
	if pulled != 6 {
		t.Errorf("元のイテレータから取り出した数 = %d, want 6", pulled)
	}
}
