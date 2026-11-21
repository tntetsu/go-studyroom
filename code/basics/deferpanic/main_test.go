package main

import "testing"

func TestTry(t *testing.T) {
	if err := Try(func() {}); err != nil {
		t.Errorf("panic しない関数: err = %v, want nil", err)
	}

	err := Try(func() { panic("困った") })
	if err == nil || err.Error() != "panic: 困った" {
		t.Errorf("panic する関数: err = %v, want panic: 困った", err)
	}
}
