// count は、ファイル（指定しなければ標準入力）の行数、単語数、文字数を数えるコマンド。
// 第20回の演習1の解答例。
//
// 使い方:
//
//	count [-l] [-w] [-m] [ファイル...]
//
// -l で行数、-w で単語数、-m で文字数（改行も含めた rune の数）を表示する。
// 単語は、空白で区切られた部分（strings.Fields と同じ）とする。
// どれも指定しなければ、3つとも表示する。ファイルを複数指定すると、最後に合計も表示する。
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// counts は数えた結果。
type counts struct {
	lines, words, chars int
}

func (c *counts) add(o counts) {
	c.lines += o.lines
	c.words += o.words
	c.chars += o.chars
}

// count は r の行数、単語数、文字数を数える。
// 最後の行が改行で終わっていなくても、1行と数える。
func count(r io.Reader) (counts, error) {
	var c counts
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			c.lines++
			c.words += len(strings.Fields(line))
			c.chars += utf8.RuneCountInString(line)
		}
		if errors.Is(err, io.EOF) {
			return c, nil
		}
		if err != nil {
			return c, err
		}
	}
}

// run はコマンドを実行し、終了コードを返す。
// 入出力を引数で受け取るので、テストでは os.Stdin などの代わりに文字列を使える。
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("count", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lines := fs.Bool("l", false, "行数を表示する")
	words := fs.Bool("w", false, "単語数を表示する")
	chars := fs.Bool("m", false, "文字数を表示する")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if !*lines && !*words && !*chars {
		*lines, *words, *chars = true, true, true
	}
	show := func(c counts, name string) {
		var fields []string
		if *lines {
			fields = append(fields, fmt.Sprint(c.lines))
		}
		if *words {
			fields = append(fields, fmt.Sprint(c.words))
		}
		if *chars {
			fields = append(fields, fmt.Sprint(c.chars))
		}
		if name != "" {
			fields = append(fields, name)
		}
		fmt.Fprintln(stdout, strings.Join(fields, " "))
	}

	if fs.NArg() == 0 {
		c, err := count(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "count:", err)
			return 1
		}
		show(c, "")
		return 0
	}
	var total counts
	code := 0
	for _, name := range fs.Args() {
		c, err := countFile(name)
		if err != nil {
			fmt.Fprintln(stderr, "count:", err)
			code = 1 // 読めないファイルがあっても、残りのファイルは数える
			continue
		}
		show(c, name)
		total.add(c)
	}
	if fs.NArg() > 1 {
		show(total, "合計")
	}
	return code
}

func countFile(name string) (counts, error) {
	f, err := os.Open(name)
	if err != nil {
		return counts{}, err
	}
	defer f.Close()
	return count(f)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
