package main

import "testing"

func TestCounter(t *testing.T) {
	c1, c2 := counter(), counter()
	c1()
	c1()
	if got := c1(); got != 3 {
		t.Errorf("c1 の3回目 = %d, want 3", got)
	}
	if got := c2(); got != 1 {
		t.Errorf("c2 の1回目 = %d, want 1（c1 とは別の変数を持つ）", got)
	}
}
