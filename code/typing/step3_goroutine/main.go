// step3_goroutine は、問題文の表示とキーボード入力を並行して行う。
//
// 問題文の表示（ProblemBox.Play）をゴルーチンで動かし、そのあいだに
// main ゴルーチンがキーボードから1文字ずつ読んで正誤を判定する。
//
// 気をつけていること:
//   - 入力が終わった（端末での Ctrl-D、パイプやファイルの終端）ことを、読み取りのエラーで調べて終了する。
//     パイプやファイルでは、EOF のあとも読むたびにゼロ値の文字と EOF が返るので、
//     エラーを無視すると無限ループになる。
//   - 2つのゴルーチンが同じ端末に書き込む。textbox は Screen ごとのミューテックスで
//     出力を守るので、表示が混ざらない。
//
// この段階では端末が「行単位の入力」のままなので、入力した文字は
// Enter を押すまでプログラムに届かない。これは step4 で解決する。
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

// play はゲームを1回行い、成功したかどうかを返す。
// 入力 in と画面 scr を引数にしているのは、テストで差し替えるため。
func play(in io.Reader, scr *textbox.Screen, interval time.Duration) (bool, error) {
	scr.Clear()
	problem := []rune(text)
	pb := &ProblemBox{TextBox: scr.NewBox(3, 3, 70, 4), text: problem}
	go pb.Play(interval) // 表示は別のゴルーチンで。終了を待たずに次へ進む

	echo := scr.NewBox(3, 8, 70, 4)
	keyin := bufio.NewReader(in)
	for i := 0; ; i++ {
		r, _, err := keyin.ReadRune()
		if err != nil {
			return false, err // EOF も含めて、読めなくなったら終了
		}
		if r == '\n' {
			echo.Puts("[Enter]")
		} else {
			echo.PutRune(r)
		}
		switch {
		case i < len(problem) && r == problem[i]:
			// 正しい文字。次の文字へ
		case i == len(problem) && r == '\n':
			return true, nil // 最後まで正しく入力し、Enter を押した
		default:
			return false, nil // 途中で間違えた、または最後に Enter 以外を押した
		}
	}
}

func main() {
	scr := textbox.Std()
	ok, err := play(os.Stdin, scr, 500*time.Millisecond)
	msg := scr.NewBox(3, 13, 70, 4)
	switch {
	case errors.Is(err, io.EOF):
		msg.Puts("入力が終わりました．")
	case err != nil:
		msg.Puts(fmt.Sprintf("入力エラー: %v", err))
	case ok:
		msg.Puts("おめでとう！ 成功です．")
	default:
		msg.Puts("残念でした．キーが違います．")
	}
	scr.Move(0, 18)
	// main が終わるとプログラム全体が終わり、表示中のゴルーチンも止まる。
}
