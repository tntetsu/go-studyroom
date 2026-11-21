package main

import (
	"maps"
	"testing"
)

func TestWordCount(t *testing.T) {
	tests := []struct {
		text string
		want map[string]int
	}{
		{"", map[string]int{}},
		{"Go go GO!", map[string]int{"go": 3}},
		{"a b, a.", map[string]int{"a": 2, "b": 1}},
		{" ... ", map[string]int{}},
	}
	for _, tt := range tests {
		if got := WordCount(tt.text); !maps.Equal(got, tt.want) {
			t.Errorf("WordCount(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}
