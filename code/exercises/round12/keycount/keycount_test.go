package keycount

import (
	"sync"
	"testing"
)

// TestCounterConcurrent は、複数のゴルーチンから同時に Add しても数がずれず、
// データ競合も起きないことを確かめる（go test -race で実行する）。
func TestCounterConcurrent(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for _, r := range "Go言語" {
				c.Add(r)
			}
		})
	}
	wg.Wait()
	for _, r := range "Go言語" {
		if got := c.Count(r); got != 50 {
			t.Errorf("Count(%q) = %d, want 50", r, got)
		}
	}
	if got := c.Count('x'); got != 0 {
		t.Errorf("Count('x') = %d, want 0", got)
	}
}
