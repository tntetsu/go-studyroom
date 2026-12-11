package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

// shownAfter は、問題文を表示し終えてカウントダウンが始まるまでの時間。
var shownAfter = time.Duration(len([]rune(text))) * defaultConfig.interval

func TestPlayResults(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    result
		wantErr error
	}{
		{"成功", text + "\r", success, nil},
		{"問題文の表示中に間違えた", "Go言語が", mistake, nil},
		{"Ctrl-C", "Go\x03", interrupted, nil},
		{"入力が途中で終わる", "Go", interrupted, io.EOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				scr := textbox.NewScreen(&bytes.Buffer{})
				got, err := play(t.Context(), strings.NewReader(tt.input), scr, defaultConfig)
				if got != tt.want || !errors.Is(err, tt.wantErr) {
					t.Errorf("play(%q) = (%v, %v), want (%v, %v)", tt.input, got, err, tt.want, tt.wantErr)
				}
			})
		})
	}
}

// TestPlayBonus は、カウントダウンが始まってから正しい文字を2つ入力すると、
// 時間切れが2秒遅くなることを確かめる。
func TestPlayBonus(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pr, pw := io.Pipe()
		defer pw.Close()
		go func() {
			// 残り時間の更新（1秒ごと）と同じ時刻にならないよう、1.5秒後に入力する
			time.Sleep(shownAfter + 1500*time.Millisecond)
			_, _ = pw.Write([]byte("Go"))
		}()

		start := time.Now()
		scr := textbox.NewScreen(&bytes.Buffer{})
		got, err := play(t.Context(), pr, scr, defaultConfig)
		if got != timeout || err != nil {
			t.Fatalf("play = (%v, %v), want (%v, nil)", got, err, timeout)
		}
		want := shownAfter + defaultConfig.limit + 2*defaultConfig.bonus
		if elapsed := time.Since(start); elapsed != want {
			t.Errorf("時間切れまでの時間 = %v, want %v", elapsed, want)
		}
	})
}

// TestPlayNoBonusBeforeCountdown は、問題文の表示中に入力した文字では残り時間が延びないことを確かめる。
func TestPlayNoBonusBeforeCountdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pr, pw := io.Pipe()
		defer pw.Close()
		go func() {
			time.Sleep(time.Second) // 問題文の表示中
			_, _ = pw.Write([]byte("Go"))
		}()

		start := time.Now()
		scr := textbox.NewScreen(&bytes.Buffer{})
		got, err := play(t.Context(), pr, scr, defaultConfig)
		if got != timeout || err != nil {
			t.Fatalf("play = (%v, %v), want (%v, nil)", got, err, timeout)
		}
		if elapsed, want := time.Since(start), shownAfter+defaultConfig.limit; elapsed != want {
			t.Errorf("時間切れまでの時間 = %v, want %v", elapsed, want)
		}
	})
}
