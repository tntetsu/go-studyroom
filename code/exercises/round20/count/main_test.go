package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCount(t *testing.T) {
	tests := []struct {
		in   string
		want counts
	}{
		{"", counts{0, 0, 0}},
		{"hello world\n", counts{1, 2, 12}},
		{"Go言語\nの勉強部屋", counts{2, 2, 10}}, // 最後の行に改行がない
		{"\n\n", counts{2, 0, 2}},
	}
	for _, tt := range tests {
		got, err := count(strings.NewReader(tt.in))
		if err != nil || got != tt.want {
			t.Errorf("count(%q) = %+v, %v, want %+v", tt.in, got, err, tt.want)
		}
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("one two\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("四 五\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		args   []string
		stdin  string
		code   int
		stdout string
		stderr string // stderr に含まれるはずの文字列
	}{
		{nil, "a b c\n", 0, "1 3 6\n", ""},
		{[]string{"-l"}, "a\nb\n", 0, "2\n", ""},
		{[]string{"-w", "-m"}, "a b\n", 0, "2 4\n", ""},
		{[]string{"-l", a, b}, "", 0, "2 " + a + "\n1 " + b + "\n3 合計\n", ""},
		{[]string{"-l", a, filepath.Join(dir, "none.txt")}, "", 1, "2 " + a + "\n2 合計\n", "none.txt"},
		{[]string{"-x"}, "", 2, "", "not defined"},
	}
	for _, tt := range tests {
		var stdout, stderr strings.Builder
		code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr)
		if code != tt.code || stdout.String() != tt.stdout || !strings.Contains(stderr.String(), tt.stderr) {
			t.Errorf("run(%q) = %d, stdout %q, stderr %q; want %d, %q, %q",
				tt.args, code, stdout.String(), stderr.String(), tt.code, tt.stdout, tt.stderr)
		}
	}
}
