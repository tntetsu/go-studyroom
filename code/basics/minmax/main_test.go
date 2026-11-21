package main

import "testing"

func TestMinMax(t *testing.T) {
	tests := []struct {
		in             []int
		wantLo, wantHi int
		wantOK         bool
	}{
		{nil, 0, 0, false},
		{[]int{}, 0, 0, false},
		{[]int{4}, 4, 4, true},
		{[]int{5, 7, 9, 3, 1}, 1, 9, true},
		{[]int{-2, 0, -8}, -8, 0, true},
	}
	for _, tt := range tests {
		lo, hi, ok := MinMax(tt.in)
		if lo != tt.wantLo || hi != tt.wantHi || ok != tt.wantOK {
			t.Errorf("MinMax(%v) = %d, %d, %v, want %d, %d, %v",
				tt.in, lo, hi, ok, tt.wantLo, tt.wantHi, tt.wantOK)
		}
	}
}
