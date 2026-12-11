package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

// synctest.Test の中では時刻が疑似的に進むので、制限時間も一瞬で試せる。
// テスト関数が終わったときにゴルーチンが残って止まっていると、synctest.Test は失敗する。

var testConfig = config{interval: 200 * time.Millisecond, limit: 5 * time.Second, tick: time.Second}

const testProblem = "Go言語"

// startKeys は、in を読むキー入力のゴルーチンを起動する。
func startKeys(ctx context.Context, in io.Reader) <-chan keyEvent {
	keys := make(chan keyEvent)
	go readKeys(ctx, in, keys)
	return keys
}

func newTestScreen() *screen {
	return newScreen(textbox.NewScreen(&bytes.Buffer{}))
}

func TestPlayResults(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    result
		wantErr error
	}{
		{"成功", testProblem + "\r", success, nil},
		{"表示中に間違えた", "Gx", mistake, nil},
		{"最後に Enter 以外", testProblem + "x", mistake, nil},
		{"Ctrl-C", "G\x03", interrupted, nil},
		{"入力が途中で終わる", "Go", interrupted, io.EOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				keys := startKeys(t.Context(), strings.NewReader(tt.input))
				got, _, err := play(t.Context(), keys, newTestScreen(), testConfig, testProblem)
				if got != tt.want || !errors.Is(err, tt.wantErr) {
					t.Errorf("play(%q) = (%v, %v), want (%v, %v)", tt.input, got, err, tt.want, tt.wantErr)
				}
			})
		})
	}
}

// TestPlayElapsed は、成功までの時間を正しく返すことを確かめる。
func TestPlayElapsed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pr, pw := io.Pipe()
		defer pw.Close()
		keys := startKeys(t.Context(), pr)
		go func() {
			time.Sleep(3 * time.Second) // 3秒たってから一気に入力する
			_, _ = pw.Write([]byte(testProblem + "\r"))
		}()
		got, elapsed, err := play(t.Context(), keys, newTestScreen(), testConfig, testProblem)
		if got != success || err != nil || elapsed != 3*time.Second {
			t.Errorf("play = (%v, %v, %v), want (%v, 3s, nil)", got, elapsed, err, success)
		}
	})
}

func TestPlayTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pr, pw := io.Pipe() // 何も入力しない
		defer pw.Close()
		start := time.Now()
		got, _, err := play(t.Context(), startKeys(t.Context(), pr), newTestScreen(), testConfig, testProblem)
		if got != timeout || err != nil {
			t.Fatalf("play = (%v, %v), want (%v, nil)", got, err, timeout)
		}
		want := time.Duration(len([]rune(testProblem)))*testConfig.interval + testConfig.limit
		if elapsed := time.Since(start); elapsed != want {
			t.Errorf("時間切れまでの時間 = %v, want %v", elapsed, want)
		}
	})
}

// TestSession は、複数の問題を続けて出題し、問題ごとに記録することを確かめる。
// キー入力のゴルーチンは1つだけなので、前の問題のキーが次の問題に紛れ込まない。
func TestSession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		problems := []string{"ab", "cd", "ef"}
		// 1問目は成功、Enter で次へ、2問目は間違い、
		// 待っているあいだに押したキー（x）は読み捨てて Enter で次へ、3問目は成功
		input := "ab\r" + "\r" + "cx" + "x\r" + "ef\r"
		keys := startKeys(t.Context(), strings.NewReader(input))
		records, err := session(t.Context(), keys, newTestScreen(), testConfig, problems, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		want := []result{success, mistake, success}
		if len(records) != len(want) {
			t.Fatalf("記録の数 = %d, want %d", len(records), len(want))
		}
		for i, r := range records {
			if r.Problem != problems[i] || r.Result != want[i] {
				t.Errorf("records[%d] = %+v, want %s %v", i, r, problems[i], want[i])
			}
		}
	})
}

func TestSessionInterrupted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		keys := startKeys(t.Context(), strings.NewReader("ab\r\x03"))
		records, err := session(t.Context(), keys, newTestScreen(), testConfig, []string{"ab", "cd"}, slog.New(slog.DiscardHandler))
		if err != nil || len(records) != 1 || records[0].Result != success {
			t.Errorf("session = %+v, %v; 1問目のあとの Ctrl-C で終わるはず", records, err)
		}
	})
}

func TestResultText(t *testing.T) {
	for r := success; r <= interrupted; r++ {
		text, err := r.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		var back result
		if err := back.UnmarshalText(text); err != nil || back != r {
			t.Errorf("%s を読み直すと %v, %v", text, back, err)
		}
	}
	if _, err := result(99).MarshalText(); err == nil {
		t.Error("不正な結果がエラーにならない")
	}
}
