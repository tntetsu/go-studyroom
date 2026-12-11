package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

// synctest.Test の中では時刻が疑似的に進むので、5秒の制限時間も一瞬で試せる。
// また、テスト関数が終わったときにゴルーチンが残って止まっていると、
// synctest.Test はデッドロックとして失敗する。ゴルーチンリークの検出にもなる。

func TestPlayResults(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    result
		wantErr error
	}{
		{"成功", text + "\r", success, nil},
		{"問題文の表示中に間違えた", "Go言語が", mistake, nil}, // 表示のゴルーチンが送信で止まらないこと
		{"最後に Enter 以外", text + "x", mistake, nil},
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

func TestPlayTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pr, pw := io.Pipe() // 何も入力しない
		defer pw.Close()    // 最後に入力を閉じ、キー入力のゴルーチンを終わらせる

		start := time.Now()
		scr := textbox.NewScreen(&bytes.Buffer{})
		got, err := play(t.Context(), pr, scr, defaultConfig)
		if got != timeout || err != nil {
			t.Fatalf("play = (%v, %v), want (%v, nil)", got, err, timeout)
		}
		// 問題文の表示（文字数 × 0.5秒）＋制限時間5秒で時間切れになるはず
		want := time.Duration(len([]rune(text)))*defaultConfig.interval + defaultConfig.limit
		if elapsed := time.Since(start); elapsed != want {
			t.Errorf("時間切れまでの時間 = %v, want %v", elapsed, want)
		}
	})
}

func TestPlayCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pr, pw := io.Pipe()
		defer pw.Close()

		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		scr := textbox.NewScreen(&bytes.Buffer{})
		got, err := play(ctx, pr, scr, defaultConfig)
		if got != interrupted || err != nil {
			t.Fatalf("play = (%v, %v), want (%v, nil)", got, err, interrupted)
		}
	})
}

// TestPlayEcho は、問題文の表示と並行して、入力した文字が入力欄に表示されることを確かめる。
func TestPlayEcho(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		scr := textbox.NewScreen(&buf)
		got, err := play(t.Context(), strings.NewReader(text+"\r"), scr, defaultConfig)
		if got != success || err != nil {
			t.Fatalf("play = (%v, %v)", got, err)
		}
		// 入力欄（4行目から始まる領域の1行目 = 画面の9行目）に「Go」が正しく表示されている
		if !strings.Contains(buf.String(), "\x1b[9;4HG") {
			t.Error("入力欄の1文字目が期待した位置に表示されていない")
		}
	})
}

// TestPlayKeyAtDeadline は、期限ちょうどに届いたキーは判定せず、時間切れにすることを確かめる。
// 期限の知らせとキーが同時に届くと、select はどちらを選ぶか決まっていない。
// どちらが選ばれても時間切れになるはず。
func TestPlayKeyAtDeadline(t *testing.T) {
	for range 20 { // select の選び方は実行ごとに変わるので、何度か試す
		synctest.Test(t, func(t *testing.T) {
			pr, pw := io.Pipe()
			defer pw.Close()
			shownAfter := time.Duration(len([]rune(text))) * defaultConfig.interval
			go func() {
				time.Sleep(shownAfter + defaultConfig.limit) // ちょうど期限の時刻に入力する
				_, _ = pw.Write([]byte(text + "\r"))
			}()
			scr := textbox.NewScreen(&bytes.Buffer{})
			got, err := play(t.Context(), pr, scr, defaultConfig)
			if got != timeout || err != nil {
				t.Fatalf("play = (%v, %v), want (%v, nil)", got, err, timeout)
			}
		})
	}
}
