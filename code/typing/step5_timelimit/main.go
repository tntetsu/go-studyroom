// step5_timelimit は、制限時間つきのタイピングゲーム。
//
// 問題文を表示し終えてから5秒以内に、問題文と Enter を正しく入力できれば成功。
// キーを押すたびにベルを鳴らす。
//
// # 並行処理で気をつけること
//
// 問題文の表示、キー入力、カウントダウンをそれぞれゴルーチンで動かすとき、
// 素直に書くと次の問題が起きやすい。
//
//  1. 送信したまま止まるゴルーチン（ゴルーチンリーク）:
//     終わったことをバッファなしのチャネルで main に送る作りにすると、
//     main は最初に届いた結果で select を抜けるので、そのあと他のゴルーチンが
//     送信したとき、受け取る相手がいないため永久に止まる。
//     たとえば問題文を表示している途中で入力を間違えると、問題文を表示し終えた
//     ゴルーチンが送信で止まる。すぐ終了するプログラムでは表に出ないが、
//     長く動くプログラムでは止まったゴルーチンがたまり続ける。
//  2. 止める手段がない: ゲームが終わったことを表示やカウントダウンの
//     ゴルーチンに伝える方法を用意しておかないと、それらを止められない。
//  3. 端末への同時書き込み: 複数のゴルーチンが同じ端末に書くので、
//     出力を守らないと表示が混ざるおそれがある（textbox はミューテックスで守る）。
//  4. 入力の終わり（EOF）と Ctrl-C: 読み取りのエラーを調べないと、EOF で誤判定する。
//     Ctrl-C で中断したときも、端末を元に戻してから終わる必要がある。
//
// # 構成
//
//   - 判定やカウントダウンなどゲームの状態は、main ゴルーチン（play 関数）だけが持つ。
//     他のゴルーチンとはチャネルでやり取りし、変数は共有しない。
//   - 「もう終わり」は context.Context のキャンセルで全ゴルーチンに伝える。
//   - 問題文を表示し終えたことは、チャネルを close して知らせる。
//     close は何度受信しても止まらないので、受信側がいなくても送信側が止まることはない。
//   - キー入力のゴルーチンは、送信するときに ctx.Done() も select で待つ。
//     受け取る相手がいなくなっても送信で止まらない。
//   - play から戻る前に sync.WaitGroup で表示のゴルーチンの終了を待つ。
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"time"

	"golang.org/x/term"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

const text = "Go言語は、Googleが開発したプログラミング言語です。"

const (
	keyCtrlC = 0x03
	keyEnter = '\r'
)

// result はゲームの結果。
type result int

const (
	success     result = iota // 成功
	mistake                   // キーを間違えた
	timeout                   // 時間切れ
	interrupted               // Ctrl-C などで中断
)

func (r result) String() string {
	switch r {
	case success:
		return "おめでとう！ 成功です．"
	case mistake:
		return "残念でした．キーが違います．"
	case timeout:
		return "残念でした．時間切れです．"
	case interrupted:
		return "中断しました．"
	default:
		return fmt.Sprintf("result(%d)", int(r))
	}
}

// config はゲームの時間の設定。
type config struct {
	interval time.Duration // 問題文を1文字表示する間隔
	limit    time.Duration // 問題文を表示し終えてからの制限時間
	tick     time.Duration // 残り時間の表示を更新する間隔
}

var defaultConfig = config{
	interval: 500 * time.Millisecond,
	limit:    5 * time.Second,
	tick:     time.Second,
}

// ProblemBox は問題文を1文字ずつ表示する領域。
type ProblemBox struct {
	*textbox.TextBox
	text []rune
}

// Play は問題文を interval ごとに1文字ずつ表示する。
// 表示し終えたら done を close する。ctx がキャンセルされたら途中でやめる。
func (pb *ProblemBox) Play(ctx context.Context, interval time.Duration, done chan<- struct{}) {
	pb.Clear()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for _, r := range pb.text {
		pb.PutRune(r)
		select {
		case <-ctx.Done():
			return // ゲームが終わったので表示をやめる
		case <-ticker.C:
		}
	}
	pb.Puts("[Enter]")
	close(done) // 「表示し終えた」ことを知らせる。受信側がいなくても止まらない
}

// keyEvent はキー入力のゴルーチンから届く1文字（またはエラー）。
type keyEvent struct {
	r   rune
	err error
}

// readKeys は in から1文字ずつ読み、keys に送る。
// 読み込みでエラーになったら、それを送って終わる。
//
// ReadRune は入力があるまで止まり、途中で止める手段がない。そのため、
// ゲームが終わったあともこのゴルーチンは次のキー入力（またはプログラムの終了）まで残る。
// ただし送信では ctx.Done() も待つので、受け取る相手がいなくても止まり続けることはない。
func readKeys(ctx context.Context, in io.Reader, keys chan<- keyEvent) {
	br := bufio.NewReader(in)
	for {
		r, _, err := br.ReadRune()
		select {
		case keys <- keyEvent{r, err}:
		case <-ctx.Done():
			return
		}
		if err != nil {
			return
		}
	}
}

// play はゲームを1回行い、その結果を返す。
// 入力が読めなくなったときは、そのエラーを返す。
func play(ctx context.Context, in io.Reader, scr *textbox.Screen, cfg config) (result, error) {
	// defer は登録と逆の順に実行される。
	// 先に cancel() で全ゴルーチンに終わりを伝え、それから wg.Wait() で終了を待つ。
	var wg sync.WaitGroup
	defer wg.Wait()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	scr.Clear()
	problem := []rune(text)
	pb := &ProblemBox{TextBox: scr.NewBox(3, 3, 70, 4), text: problem}
	echo := scr.NewBox(3, 8, 70, 4)
	countdown := scr.NewBox(3, 18, 70, 1)

	shown := make(chan struct{})
	wg.Go(func() { pb.Play(ctx, cfg.interval, shown) })

	keys := make(chan keyEvent)
	go readKeys(ctx, in, keys) // 止められないので WaitGroup では待たない（readKeys の説明を参照）

	var (
		i         int              // 次に入力すべき文字の位置
		tick      <-chan time.Time // 表示し終えるまでは nil（nil チャネルの受信は永久に待つので、select で選ばれない）
		remaining = cfg.limit
	)
	showRemaining := func() {
		countdown.Clear()
		countdown.Puts(fmt.Sprintf("あと%d秒", (remaining+time.Second-1)/time.Second))
	}

	for {
		select {
		case <-ctx.Done(): // 呼び出し側からのキャンセル（シグナルなど）
			return interrupted, nil

		case <-shown: // 問題文を表示し終えた。ここからカウントダウンを始める
			shown = nil // close されたチャネルは何度でも受信できてしまうので、以後は選ばれないようにする
			ticker := time.NewTicker(cfg.tick)
			defer ticker.Stop()
			tick = ticker.C
			showRemaining()

		case <-tick:
			remaining -= cfg.tick
			if remaining <= 0 {
				countdown.Clear()
				countdown.Puts("時間切れ！")
				return timeout, nil
			}
			showRemaining()

		case ev := <-keys:
			if ev.err != nil {
				return interrupted, ev.err
			}
			scr.Bell()
			r := ev.r
			if r == keyCtrlC {
				return interrupted, nil
			}
			isEnter := r == keyEnter || r == '\n'
			if isEnter {
				echo.Puts("[Enter]")
			} else {
				echo.PutRune(r)
			}
			switch {
			case i < len(problem) && r == problem[i]:
				i++
			case i == len(problem) && isEnter:
				return success, nil
			default:
				return mistake, nil
			}
		}
	}
}

// run は端末を raw モードにしてゲームを実行し、終了コードを返す。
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
		_ = term.Restore(fd, oldState)
		fmt.Println()
	}()
	scr.HideCursor()

	// raw モードの Ctrl-C は文字として届くが、kill コマンドなどで送られた
	// 割り込みシグナルでも、端末を戻してから終わるようにする。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	res, err := play(ctx, os.Stdin, scr, defaultConfig)
	msg := scr.NewBox(3, 13, 70, 4)
	if err != nil && !errors.Is(err, io.EOF) {
		msg.Puts(fmt.Sprintf("入力エラー: %v", err))
		return 1
	}
	msg.Puts(res.String())
	scr.Move(0, 20)
	if res != success {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}
