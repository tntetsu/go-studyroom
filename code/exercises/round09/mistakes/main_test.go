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
		name     string
		input    string
		mistakes int
		wantErr  error
	}{
		{"間違いなし", text + "\n", 0, nil},
		{"1文字間違えた", strings.Replace(text, "は", "が", 1) + "\n", 1, nil},
		{"最後に余計な文字", text + "xy\n", 2, nil},
		{"途中で入力が終わる", "Go語", 1, io.EOF}, // 「言」のところに「語」
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scr := textbox.NewScreen(&bytes.Buffer{})
			got, err := play(strings.NewReader(tt.input), scr, time.Millisecond)
			if got != tt.mistakes || !errors.Is(err, tt.wantErr) {
				t.Errorf("play(%q) = (%d, %v), want (%d, %v)", tt.input, got, err, tt.mistakes, tt.wantErr)
			}
		})
	}
}
