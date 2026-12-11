package main

import (
	"fmt"
	"io"
	"testing"
)

// *LineCounter が io.Writer と fmt.Stringer を満たすことを、コンパイル時に確かめる。
var (
	_ io.Writer    = (*LineCounter)(nil)
	_ fmt.Stringer = (*LineCounter)(nil)
)

func TestLineCounter(t *testing.T) {
	var c LineCounter
	fmt.Fprintf(&c, "a\nb\n")
	fmt.Fprint(&c, "c")      // 改行がなければ数えない
	fmt.Fprintln(&c, "d", 1) // Fprintln は最後に改行を書く
	if got, want := c.String(), "3行"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
