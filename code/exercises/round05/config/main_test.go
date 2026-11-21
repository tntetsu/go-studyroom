package main

import (
	"errors"
	"strings"
	"testing"
)

func TestParseDuplicateKey(t *testing.T) {
	_, err := Parse(strings.NewReader("a = 1\nb = 2\na = 3\n"))
	se, ok := errors.AsType[*SyntaxError](err)
	if !ok || se.Line != 3 {
		t.Fatalf("err = %v, want 3行目の *SyntaxError", err)
	}
	if want := "3行目: キー a が2回目"; err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestLoadDuplicateKey(t *testing.T) {
	if _, err := Load("testdata/dup.conf"); err == nil {
		t.Error("dup.conf: err = nil, want error")
	}
}
