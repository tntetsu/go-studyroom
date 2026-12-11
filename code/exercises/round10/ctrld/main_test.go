package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

func TestPlay(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		ok      bool
		wantErr error
	}{
		{"成功（raw モードの Enter）", text + "\r", true, nil},
		{"成功（改行）", text + "\n", true, nil},
		{"途中で間違い", "Go言語が", false, nil},
		{"Ctrl-C で中断", "Go\x03", false, errInterrupted},
		{"Ctrl-D で中断", "Go\x04", false, errInterrupted},
		{"入力が途中で終わる", "Go", false, io.EOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scr := textbox.NewScreen(&bytes.Buffer{})
			ok, err := play(strings.NewReader(tt.input), scr, time.Millisecond)
			if ok != tt.ok || !errors.Is(err, tt.wantErr) {
				t.Errorf("play(%q) = (%v, %v), want (%v, %v)", tt.input, ok, err, tt.ok, tt.wantErr)
			}
		})
	}
}
