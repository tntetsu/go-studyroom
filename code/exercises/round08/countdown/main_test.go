package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

// moveSeq はカーソルを移動するエスケープシーケンス（ESC[行;列H）。
var moveSeq = regexp.MustCompile("\x1b\\[[0-9]+;[0-9]+H")

// synctest.Test の中では時刻が疑似的に進むので、3秒のカウントダウンも一瞬で終わる。
func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		cb := &CountdownBox{TextBox: textbox.NewScreen(&buf).NewBox(0, 0, 20, 1)}
		start := time.Now()
		cb.Run(3, time.Second)
		if elapsed := time.Since(start); elapsed != 3*time.Second {
			t.Errorf("かかった時間 = %v, want 3s", elapsed)
		}
		// 移動のシーケンスと、Clear が書く空白を除くと、表示した文字が順に並ぶ
		got := strings.ReplaceAll(moveSeq.ReplaceAllString(buf.String(), ""), " ", "")
		if want := "あと3秒あと2秒あと1秒時間切れ！"; got != want {
			t.Errorf("表示した文字 = %q, want %q", got, want)
		}
	})
}
