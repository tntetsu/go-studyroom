// step2_play は、問題文を0.5秒ごとに1文字ずつ表示する。
//
// *textbox.TextBox を埋め込んだ型 ProblemBox を定義し、
// TextBox のメソッド（Clear、PutRune、Puts）を ProblemBox のメソッドとして使う。
package main

import (
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

const text = "The Go programming language is an open source project to make programmers more productive."

// ProblemBox は問題文を1文字ずつ表示する領域。
type ProblemBox struct {
	*textbox.TextBox        // 埋め込み（型名だけを書く）
	text             []rune // 問題文（1文字ずつ扱うので rune のスライスにする）
}

// NewProblemBox は位置、大きさ、問題文を指定して ProblemBox を作る。
func NewProblemBox(x, y, w, h int, s string) *ProblemBox {
	return &ProblemBox{TextBox: textbox.New(x, y, w, h), text: []rune(s)}
}

// Play は問題文を interval ごとに1文字ずつ表示し、最後に [Enter] と表示する。
//
// 間隔は time.Duration の定数を使って 500 * time.Millisecond のように書く。
// 5e8（ナノ秒）のような数値でも書けるが、読みにくい。
func (pb *ProblemBox) Play(interval time.Duration) {
	pb.Clear() // 埋め込んだ TextBox の Clear
	for _, r := range pb.text {
		pb.PutRune(r)
		time.Sleep(interval)
	}
	pb.Puts("[Enter]")
}

func main() {
	textbox.Clear()
	pb := NewProblemBox(3, 3, 70, 4, text)
	pb.Play(500 * time.Millisecond)
	textbox.Move(0, 8)
}
