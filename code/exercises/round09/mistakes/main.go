// mistakes は、問題文の表示とキーボード入力を並行して行い、間違えても最後まで入力させて、
// 間違えた文字の数を表示する。
// 第9回の演習1の解答例。typing/step3_goroutine の play を変えたもの。
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

const text = "Go言語は、Googleが開発したプログラミング言語です。"

// ProblemBox は問題文を1文字ずつ表示する領域。
type ProblemBox struct {
	*textbox.TextBox
	text []rune
}

// Play は問題文を interval ごとに1文字ずつ表示し、最後に [Enter] と表示する。
func (pb *ProblemBox) Play(interval time.Duration) {
	pb.Clear()
	for _, r := range pb.text {
		pb.PutRune(r)
		time.Sleep(interval)
	}
	pb.Puts("[Enter]")
}

// play はゲームを1回行い、間違えたキーの数を返す。
// 問題文と同じ数の文字を入力したあと、Enter を押すまで続ける。
// そのあいだに Enter 以外のキーを押したら、それも間違いに数える。
func play(in io.Reader, scr *textbox.Screen, interval time.Duration) (int, error) {
	scr.Clear()
	problem := []rune(text)
	pb := &ProblemBox{TextBox: scr.NewBox(3, 3, 70, 4), text: problem}
	go pb.Play(interval)

	echo := scr.NewBox(3, 8, 70, 4)
	keyin := bufio.NewReader(in)
	mistakes := 0
	for i := 0; ; i++ {
		r, _, err := keyin.ReadRune()
		if err != nil {
			return mistakes, err
		}
		if r == '\n' {
			echo.Puts("[Enter]")
		} else {
			echo.PutRune(r)
		}
		switch {
		case i >= len(problem) && r == '\n':
			return mistakes, nil // 最後まで入力し、Enter を押した
		case i >= len(problem) || r != problem[i]:
			mistakes++ // 違う文字、または最後に Enter 以外を押した
		}
	}
}

func main() {
	scr := textbox.Std()
	mistakes, err := play(os.Stdin, scr, 500*time.Millisecond)
	msg := scr.NewBox(3, 13, 70, 4)
	switch {
	case errors.Is(err, io.EOF):
		msg.Puts("入力が終わりました．")
	case err != nil:
		msg.Puts(fmt.Sprintf("入力エラー: %v", err))
	case mistakes == 0:
		msg.Puts("おめでとう！ 間違いなしです．")
	default:
		msg.Puts(fmt.Sprintf("間違えたのは%d文字でした．", mistakes))
	}
	scr.Move(0, 18)
}
