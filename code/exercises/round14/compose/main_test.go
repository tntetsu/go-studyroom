package main

import "testing"

func TestCompose(t *testing.T) {
	square := func(x int) int { return x * x }
	neg := func(x int) int { return -x }
	h := Compose(square, neg)
	for _, x := range []int{-3, 0, 4} {
		if got, want := h(x), x*x; got != want {
			t.Errorf("Compose(square, neg)(%d) = %d, want %d", x, got, want)
		}
	}
	if got := Compose(neg, square)(3); got != -9 {
		t.Errorf("Compose(neg, square)(3) = %d, want -9", got)
	}
}
