package main

import (
	"errors"
	"flag"
	"strings"
	"testing"
	"time"
)

func TestParseOptions(t *testing.T) {
	var out strings.Builder
	opts, err := parseOptions([]string{"-limit", "10s", "-file", "q.txt", "-interval=50ms"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	want := options{file: "q.txt", limit: 10 * time.Second, interval: 50 * time.Millisecond}
	if opts != want {
		t.Errorf("opts = %+v, want %+v", opts, want)
	}

	opts, err = parseOptions(nil, &out)
	if err != nil {
		t.Fatal(err)
	}
	if opts.limit != 5*time.Second || opts.interval != 200*time.Millisecond {
		t.Errorf("既定値 = %+v", opts)
	}
}

func TestParseOptionsErrors(t *testing.T) {
	tests := []struct {
		args []string
		msg  string // output に含まれるはずの文字列
	}{
		{[]string{"-limit", "5"}, "invalid value"},   // 単位のない時間
		{[]string{"-unknown"}, "not defined"},        // 知らないオプション
		{[]string{"extra"}, "余分な引数"},                 // オプションでない引数
		{[]string{"-limit", "-1s"}, "正の時間を指定してください"}, // 負の時間
	}
	for _, tt := range tests {
		var out strings.Builder
		_, err := parseOptions(tt.args, &out)
		if err == nil {
			t.Errorf("parseOptions(%q) がエラーを返さない", tt.args)
			continue
		}
		if !strings.Contains(out.String(), tt.msg) {
			t.Errorf("parseOptions(%q) の出力に %q がない:\n%s", tt.args, tt.msg, out.String())
		}
	}
}

func TestParseOptionsHelp(t *testing.T) {
	var out strings.Builder
	_, err := parseOptions([]string{"-h"}, &out)
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("err = %v, want flag.ErrHelp", err)
	}
	if !strings.Contains(out.String(), "使い方: step6_cli") || !strings.Contains(out.String(), "-limit 時間") {
		t.Errorf("使い方の説明が出ていない:\n%s", out.String())
	}
}
