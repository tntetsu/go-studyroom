// extend は、制限時間つきのタイピングゲーム。カウントダウンが始まったあとは、
// 正しい文字を入力するたびに、時間切れになる時刻（期限）が1秒延びる。
// 第11回の演習1の解答例。typing/step5_timelimit を変えたもの。
//
// 期限は main ゴルーチン（play 関数）だけが持つ変数なので、キー入力を受け取る
// case の中で延ばすだけでよい。ほかのゴルーチンと共有していないので、ロックは要らない。
// 期限を延ばしたら、期限を知らせる Timer も Reset で延ばした期限に合わせる
// （Go 1.23 からは、Reset の前に Timer のチャネルを空にする必要はない）。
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
	bonus    time.Duration // カウントダウンが始まったあと、正しい文字1つごとに延ばす時間
}

var defaultConfig = config{
	interval: 500 * time.Millisecond,
	limit:    5 * time.Second,
	tick:     time.Second,
	bonus:    time.Second,
}

// ProblemBox は問題文を1文字ずつ表示する領域。
type ProblemBox struct {
	*textbox.TextBox
	text []rune
}

// Play は問題文を interval ごとに1文字ずつ表示する。
// 表示し終えたら done を close する。1文字表示するたびに ctx のキャンセルを確かめ、
// キャンセルされていれば表示を途中でやめる。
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
// ReadRune は入力があるまで止まり、ctx をキャンセルしても途中で戻らない。そのため、
// ゲームが終わったあともこのゴルーチンは次のキー入力（またはプログラムの終了）まで残る。
// キーが押されなければ残り続けるので、play を何度も呼ぶプログラムでは、このゴルーチンがたまる。
// 送信では ctx.Done() も待つので、キーが押されたあと、受け取る相手がいないまま
// 送信で止まり続けることはない。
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
		i        int              // 次に入力すべき文字の位置
		deadline time.Time        // 時間切れになる時刻
		timer    *time.Timer      // 期限を知らせる Timer。表示し終えるまでは nil
		timeUp   <-chan time.Time // 期限の知らせ。表示し終えるまでは nil（nil チャネルの受信は永久に待つので、select で選ばれない）
		tick     <-chan time.Time // 残り時間の表示を更新する知らせ。これも表示し終えるまでは nil
	)
	// expired は、カウントダウンが始まっていて、期限を過ぎていれば true を返す。
	expired := func() bool {
		return timeUp != nil && !time.Now().Before(deadline)
	}
	showRemaining := func() {
		remaining := time.Until(deadline)
		countdown.Clear()
		countdown.Puts(fmt.Sprintf("あと%d秒", (remaining+time.Second-1)/time.Second))
	}
	showTimeout := func() {
		countdown.Clear()
		countdown.Puts("時間切れ！")
	}

	for {
		select {
		case <-ctx.Done(): // 呼び出し側からのキャンセル（シグナルなど）
			return interrupted, nil

		case <-shown: // 問題文を表示し終えた。ここからカウントダウンを始める
			shown = nil // close されたチャネルは何度でも受信できてしまうので、以後は選ばれないようにする
			deadline = time.Now().Add(cfg.limit)
			timer = time.NewTimer(cfg.limit)
			defer timer.Stop()
			timeUp = timer.C
			ticker := time.NewTicker(cfg.tick)
			defer ticker.Stop()
			tick = ticker.C
			showRemaining()

		case <-timeUp:
			showTimeout()
			return timeout, nil

		case <-tick:
			if expired() { // 期限の知らせより先に、この case が選ばれることがある
				showTimeout()
				return timeout, nil
			}
			showRemaining()

		case ev := <-keys:
			if ev.err != nil {
				return interrupted, ev.err
			}
			if expired() { // 期限を過ぎてから届いたキーは判定しない
				showTimeout()
				return timeout, nil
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
				if timer != nil { // カウントダウンが始まっていれば、期限を延ばす
					deadline = deadline.Add(cfg.bonus)
					timer.Reset(time.Until(deadline))
					showRemaining()
				}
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
		if err := term.Restore(fd, oldState); err != nil {
			// 戻せなかったことを知らせる。端末は「stty sane」などで手で戻せる
			fmt.Fprintln(os.Stderr, "端末の設定を戻せませんでした:", err)
		}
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
