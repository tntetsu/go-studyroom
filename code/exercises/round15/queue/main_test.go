package main

import "testing"

func TestQueue(t *testing.T) {
	var q Queue[int]
	for i := range 3 {
		q.Push(i)
	}
	for want := range 3 {
		if got, ok := q.Pop(); !ok || got != want {
			t.Fatalf("Pop() = (%d, %v), want (%d, true)", got, ok, want)
		}
	}
	if _, ok := q.Pop(); ok {
		t.Error("空の Queue から取り出せた")
	}

	var qs Queue[string]
	qs.Push("a")
	if got, _ := qs.Pop(); got != "a" {
		t.Errorf("Queue[string] の Pop() = %q, want %q", got, "a")
	}
}
