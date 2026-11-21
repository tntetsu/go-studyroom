package main

import (
	"maps"
	"slices"
	"testing"
)

func TestCharCount(t *testing.T) {
	counts, order := CharCount("すもももももももものうち")
	wantCounts := map[rune]int{'す': 1, 'も': 8, 'の': 1, 'う': 1, 'ち': 1}
	wantOrder := []rune{'す', 'も', 'の', 'う', 'ち'}
	if !maps.Equal(counts, wantCounts) {
		t.Errorf("counts = %v, want %v", counts, wantCounts)
	}
	if !slices.Equal(order, wantOrder) {
		t.Errorf("order = %q, want %q", order, wantOrder)
	}
}

func TestCharCountEmpty(t *testing.T) {
	counts, order := CharCount("")
	if len(counts) != 0 || len(order) != 0 {
		t.Errorf(`CharCount("") = %v, %q, want empty`, counts, order)
	}
}
