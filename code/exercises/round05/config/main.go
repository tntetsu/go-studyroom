// config は、「キー = 値」の形の設定ファイルを読み、キーと値を表示する。
//
// 使い方:
//
//	config ファイル名
//
// 空行と、# で始まる行は読み飛ばす。読めなかったときは、理由を表示して終了コード1で終わる。
// 第5回の演習1の解答例で、同じキーが2回出てきたら誤りにするようにしたもの。
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
)

// SyntaxError は設定ファイルの書き方の誤りを表す。
type SyntaxError struct {
	Line int    // 何行目か（1から数える）
	Msg  string // 何が誤りか
}

// Error はエラーの説明を返す。このメソッドがあるので、*SyntaxError は error として使える。
func (e *SyntaxError) Error() string {
	return fmt.Sprintf("%d行目: %s", e.Line, e.Msg)
}

// Parse は r から設定を読み、キーと値のマップを返す。
// 書き方の誤りは、すべての行について *SyntaxError を作り、errors.Join でまとめて返す。
func Parse(r io.Reader) (map[string]string, error) {
	cfg := make(map[string]string)
	var errs []error
	sc := bufio.NewScanner(r)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			errs = append(errs, &SyntaxError{Line: line, Msg: "= がない"})
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			errs = append(errs, &SyntaxError{Line: line, Msg: "キーが空"})
			continue
		}
		if _, ok := cfg[key]; ok {
			errs = append(errs, &SyntaxError{Line: line, Msg: "キー " + key + " が2回目"})
			continue
		}
		cfg[key] = strings.TrimSpace(value)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return cfg, nil
}

// Load はファイル path から設定を読む。
// 書き方の誤りは、ファイル名を付けたエラーで包んで返す（%w で包むので、元のエラーも調べられる）。
func Load(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() // どの return で抜けても、ファイルを閉じる

	cfg, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "使い方: config ファイル名")
		os.Exit(2)
	}

	cfg, err := Load(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)

		// エラーの種類を調べて、補足の説明を出す。
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "ファイル名を確かめてください")
		}
		if se, ok := errors.AsType[*SyntaxError](err); ok {
			fmt.Fprintf(os.Stderr, "最初の誤りは%d行目です\n", se.Line)
		}
		os.Exit(1)
	}

	for _, key := range slices.Sorted(maps.Keys(cfg)) {
		fmt.Printf("%s = %s\n", key, cfg[key])
	}
}
