package main

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

var _ io.Writer = UpperWriter{}

func TestUpperWriter(t *testing.T) {
	var buf bytes.Buffer
	u := UpperWriter{w: &buf}
	fmt.Fprintf(u, "go %s é 日本", "lang")
	if got, want := buf.String(), "GO LANG é 日本"; got != want {
		t.Errorf("書かれた内容 = %q, want %q", got, want)
	}
}

// TestUpperWriterSplitUTF8 は、UTF-8 の1文字が2回の Write に分かれても壊れないことと、
// 渡した p を書き換えないことを確かめる。
func TestUpperWriterSplitUTF8(t *testing.T) {
	var buf bytes.Buffer
	u := UpperWriter{w: &buf}
	e := []byte("é") // 2バイト
	for _, part := range [][]byte{e[:1], e[1:]} {
		if n, err := u.Write(part); n != len(part) || err != nil {
			t.Fatalf("Write = (%d, %v), want (%d, nil)", n, err, len(part))
		}
	}
	if got := buf.String(); got != "é" {
		t.Errorf("書かれた内容 = %q, want %q", got, "é")
	}

	p := []byte("abc")
	_, _ = u.Write(p)
	if string(p) != "abc" {
		t.Errorf("Write が p を書き換えた: %q", p)
	}
}
