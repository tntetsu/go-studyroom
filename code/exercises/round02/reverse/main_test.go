package main

import (
	"slices"
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		in, want []int
	}{
		{nil, nil},
		{[]int{1}, []int{1}},
		{[]int{1, 2}, []int{2, 1}},
		{[]int{5, 7, 9, 3, 1}, []int{1, 3, 9, 7, 5}},
	}
	for _, tt := range tests {
		got := slices.Clone(tt.in)
		Reverse(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Reverse(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
