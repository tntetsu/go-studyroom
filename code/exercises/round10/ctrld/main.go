// ctrld は、端末を raw モードにして、Enter を待たずに判定するタイピングゲーム。
// Ctrl-C に加えて Ctrl-D でも中断できる。
// 第10回の演習1の解答例。typing/step4_rawmode を変えたもの。
//
// raw モードでは、端末が Ctrl-D を「入力の終わり」として扱わないので、
// 読み取りが EOF になることはなく、Ctrl-D は文字（0x04）としてそのまま届く。
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/term"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

const text = "Go言語は、Googleが開発したプログラミング言語です。"

const (
	keyCtrlC = 0x03 // raw モードでは Ctrl-C がこの文字として届く
	keyCtrlD = 0x04 // raw モードでは Ctrl-D もこの文字として届く（EOF にならない）
	keyEnter = '\r' // raw モードでは Enter が '\r' として届く
)

// errInterrupted は Ctrl-C で中断されたことを表す。
var errInterrupted = errors.New("中断しました")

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
func play(in io.Reader, scr *textbox.Screen, interval time.Duration) (bool, error) {
	scr.Clear()
	problem := []rune(text)
	pb := &ProblemBox{TextBox: scr.NewBox(3, 3, 70, 4), text: problem}
	go pb.Play(interval)

	echo := scr.NewBox(3, 8, 70, 4)
	keyin := bufio.NewReader(in)
	for i := 0; ; i++ {
		r, _, err := keyin.ReadRune()
		if err != nil {
			return false, err
		}
		if r == keyCtrlC || r == keyCtrlD {
			return false, errInterrupted
		}
		if r == keyEnter || r == '\n' {
			echo.Puts("[Enter]")
		} else {
			echo.PutRune(r) // raw モードでは端末が文字を表示しないので、自分で表示する
		}
		switch {
		case i < len(problem) && r == problem[i]:
		case i == len(problem) && (r == keyEnter || r == '\n'):
			return true, nil
		default:
			return false, nil
		}
	}
}

// run はゲームを実行し、終了コードを返す。
//
// 端末を元に戻す処理は defer で書く。ただし os.Exit を呼ぶと defer は実行されない。
// そこで main から run を呼び、run から戻ったあとで os.Exit する形にしている。
func run() int {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		fmt.Fprintln(os.Stderr, "端末から実行してください（入力をリダイレクトすると raw モードにできません）")
		return 2
	}
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "raw モードにできません:", err)
		return 1
	}
	scr := textbox.Std()
	defer func() {
		scr.ShowCursor()
		// 保存しておいた元の状態に戻す。戻せなかったときは、そのことを知らせる
		if err := term.Restore(fd, oldState); err != nil {
			fmt.Fprintln(os.Stderr, "端末の設定を戻せませんでした:", err)
		}
		fmt.Println()
	}()
	scr.HideCursor()

	ok, err := play(os.Stdin, scr, 500*time.Millisecond)
	msg := scr.NewBox(3, 13, 70, 4)
	switch {
	case errors.Is(err, errInterrupted):
		msg.Puts("中断しました．")
	case err != nil:
		msg.Puts(fmt.Sprintf("入力エラー: %v", err))
	case ok:
		msg.Puts("おめでとう！ 成功です．")
	default:
		msg.Puts("残念でした．キーが違います．")
	}
	scr.Move(0, 18)
	if err != nil || !ok {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}
