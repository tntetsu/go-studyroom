package main

import (
	"slices"
	"testing"
)

func TestSquares(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{0, []int{}},
		{1, []int{0}},
		{5, []int{0, 1, 4, 9, 16}},
	}
	for _, tt := range tests {
		got := Squares(tt.n)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Squares(%d) = %v, want %v", tt.n, got, tt.want)
		}
		if len(got) != cap(got) {
			t.Errorf("Squares(%d): len = %d, cap = %d, want len == cap", tt.n, len(got), cap(got))
		}
	}
}
