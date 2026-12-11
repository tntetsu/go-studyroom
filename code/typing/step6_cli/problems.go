package main

import (
	"bufio"
	_ "embed" // //go:embed で string に埋め込むときは、embed パッケージを名前を使わずに import する
	"errors"
	"io"
	"os"
	"strings"
)

// defaultProblems は、-file を指定しなかったときに使う問題文。
//
//go:embed problems.txt
var defaultProblems string

// errNoProblems は、問題文が1つもないことを表す。
var errNoProblems = errors.New("問題文がありません")

// readProblems は r から問題文を1行に1問ずつ読む。
// 前後の空白を取り除き、空行と # で始まる行は読み飛ばす。
func readProblems(r io.Reader) ([]string, error) {
	var problems []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		problems = append(problems, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(problems) == 0 {
		return nil, errNoProblems
	}
	return problems, nil
}

// loadProblems は path のファイルから問題文を読む。path が空なら埋め込んだ問題文を使う。
func loadProblems(path string) ([]string, error) {
	if path == "" {
		return readProblems(strings.NewReader(defaultProblems))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() // 読むだけなので、Close のエラーは気にしなくてよい
	return readProblems(f)
}
