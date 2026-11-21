package main

import "testing"

func TestMaxIndex(t *testing.T) {
	tests := []struct {
		in        []int
		wantMax   int
		wantIndex int
		wantOK    bool
	}{
		{nil, 0, 0, false},
		{[]int{4}, 4, 0, true},
		{[]int{5, 7, 9, 3, 9}, 9, 2, true},
		{[]int{-3, -1, -2}, -1, 1, true},
	}
	for _, tt := range tests {
		m, i, ok := MaxIndex(tt.in)
		if m != tt.wantMax || i != tt.wantIndex || ok != tt.wantOK {
			t.Errorf("MaxIndex(%v) = %d, %d, %v, want %d, %d, %v",
				tt.in, m, i, ok, tt.wantMax, tt.wantIndex, tt.wantOK)
		}
	}
}
