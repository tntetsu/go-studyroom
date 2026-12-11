package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReadProblems(t *testing.T) {
	in := "# コメント\n\n  1問目  \n2問目\r\n   \n#もう1つのコメント\n3問目"
	got, err := readProblems(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"1問目", "2問目", "3問目"}; !slices.Equal(got, want) {
		t.Errorf("readProblems = %q, want %q", got, want)
	}
}

func TestReadProblemsEmpty(t *testing.T) {
	_, err := readProblems(strings.NewReader("# コメントだけ\n\n"))
	if !errors.Is(err, errNoProblems) {
		t.Errorf("err = %v, want errNoProblems", err)
	}
}

func TestLoadProblems(t *testing.T) {
	got, err := loadProblems("") // 埋め込んだ問題文
	if err != nil || len(got) == 0 {
		t.Fatalf("loadProblems(\"\") = %q, %v", got, err)
	}

	path := filepath.Join(t.TempDir(), "q.txt")
	if err := os.WriteFile(path, []byte("あ\nい\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = loadProblems(path)
	if err != nil || !slices.Equal(got, []string{"あ", "い"}) {
		t.Errorf("loadProblems = %q, %v", got, err)
	}

	if _, err := loadProblems(filepath.Join(t.TempDir(), "none.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("ない問題文のファイル: err = %v", err)
	}
}
