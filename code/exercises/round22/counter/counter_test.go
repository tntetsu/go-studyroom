package counter

import (
	"sync"
	"testing"
)

func TestZeroValue(t *testing.T) {
	var c Counter // コンストラクタを呼ばずに使える
	if got := c.Count(); got != 0 {
		t.Errorf("Count() = %d, want 0", got)
	}
	c.Inc()
	c.Inc()
	if got := c.Count(); got != 2 {
		t.Errorf("Count() = %d, want 2", got)
	}
}

// TestConcurrentInc は、同時に増やしても数え漏れがないことを確かめる（go test -race で実行する）。
func TestConcurrentInc(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 10 {
				c.Inc()
			}
		})
	}
	wg.Wait()
	if got := c.Count(); got != 1000 {
		t.Errorf("Count() = %d, want 1000", got)
	}
}
