package main

import (
	"slices"
	"testing"
)

func TestByCount(t *testing.T) {
	counts := map[string]int{"b": 2, "a": 2, "c": 3, "d": 1}
	want := []string{"c", "a", "b", "d"}
	if got := ByCount(counts); !slices.Equal(got, want) {
		t.Errorf("ByCount = %v, want %v", got, want)
	}
}
