package main

import (
	"errors"
	"io/fs"
	"maps"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	cfg, err := Parse(strings.NewReader("# コメント\n\n a = 1 \nb=x=y\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := map[string]string{"a": "1", "b": "x=y"}
	if !maps.Equal(cfg, want) {
		t.Errorf("Parse = %v, want %v", cfg, want)
	}
}

func TestParseSyntaxErrors(t *testing.T) {
	_, err := Parse(strings.NewReader("a = 1\nb\n= 3\n"))
	if err == nil {
		t.Fatal("Parse: err = nil, want error")
	}
	se, ok := errors.AsType[*SyntaxError](err)
	if !ok || se.Line != 2 {
		t.Errorf("errors.As: se = %v, want 2行目のエラー", se)
	}
	want := "2行目: = がない\n3行目: キーが空"
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestLoad(t *testing.T) {
	cfg, err := Load("testdata/good.conf")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg["rounds"] != "23" {
		t.Errorf(`cfg["rounds"] = %q, want "23"`, cfg["rounds"])
	}
}

func TestLoadErrors(t *testing.T) {
	_, err := Load("testdata/none.conf")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("存在しないファイル: err = %v, want fs.ErrNotExist", err)
	}

	_, err = Load("testdata/bad.conf")
	if _, ok := errors.AsType[*SyntaxError](err); !ok {
		t.Fatalf("bad.conf: err = %v, want *SyntaxError", err)
	}
	if !strings.HasPrefix(err.Error(), "testdata/bad.conf: ") {
		t.Errorf("err = %q, want ファイル名で始まる", err.Error())
	}
}
