package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

const (
	keyCtrlC = 0x03
	keyEnter = '\r'
)

// result は1問の結果。
type result int

const (
	success     result = iota // 成功
	mistake                   // キーを間違えた
	timeout                   // 時間切れ
	interrupted               // Ctrl-C などで中断
)

// resultNames は、記録のファイルに書く結果の名前。
var resultNames = [...]string{
	success:     "success",
	mistake:     "mistake",
	timeout:     "timeout",
	interrupted: "interrupted",
}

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

// MarshalText は、結果を記録のファイルに書く名前（"success" など）にする。
// encoding.TextMarshaler インターフェースを満たすので、JSON では文字列になる。
func (r result) MarshalText() ([]byte, error) {
	if r < 0 || int(r) >= len(resultNames) {
		return nil, fmt.Errorf("不正な結果 %d", int(r))
	}
	return []byte(resultNames[r]), nil
}

// UnmarshalText は、MarshalText が作った名前から結果を読む。
func (r *result) UnmarshalText(text []byte) error {
	for i, name := range resultNames {
		if string(text) == name {
			*r = result(i)
			return nil
		}
	}
	return fmt.Errorf("知らない結果 %q", text)
}

// config はゲームの時間の設定。
type config struct {
	interval time.Duration // 問題文を1文字表示する間隔
	limit    time.Duration // 問題文を表示し終えてからの制限時間
	tick     time.Duration // 残り時間の表示を更新する間隔
}

// ProblemBox は問題文を1文字ずつ表示する領域。
type ProblemBox struct {
	*textbox.TextBox
	text []rune
}

// Play は問題文を interval ごとに1文字ずつ表示する。
// 表示し終えたら done を close する。ctx がキャンセルされたら、表示を途中でやめる。
func (pb *ProblemBox) Play(ctx context.Context, interval time.Duration, done chan<- struct{}) {
	pb.Clear()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for _, r := range pb.text {
		pb.PutRune(r)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
	pb.Puts("[Enter]")
	close(done)
}

// keyEvent はキー入力のゴルーチンから届く1文字（またはエラー）。
type keyEvent struct {
	r   rune
	err error
}

// readKeys は in から1文字ずつ読み、keys に送る。読み込みでエラーになったら、それを送って終わる。
//
// プログラム全体で1つだけ起動し、すべての問題で同じ keys から受け取る。
// ReadRune は入力があるまで止まり、ctx をキャンセルしても戻らないので、
// 問題ごとに起動すると、前の問題のゴルーチンが残って次の問題のキーを横取りする。
// 1つにしても、入力を待っているあいだに ctx がキャンセルされれば、このゴルーチンは
// プログラムが終わるまで残る。プログラムの終了とともに終わるので、それでよいことにしている。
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

// screen はゲームの画面の各領域。
type screen struct {
	scr                           *textbox.Screen
	problem, echo, msg, countdown *textbox.TextBox
}

func newScreen(scr *textbox.Screen) *screen {
	return &screen{
		scr:       scr,
		problem:   scr.NewBox(3, 3, 70, 4),
		echo:      scr.NewBox(3, 8, 70, 4),
		msg:       scr.NewBox(3, 13, 70, 4),
		countdown: scr.NewBox(3, 18, 70, 1),
	}
}

// play は problem でゲームを1回行い、結果と、始めてから終わるまでの時間を返す。
// 入力が読めなくなったときは、そのエラーを返す。
func play(ctx context.Context, keys <-chan keyEvent, s *screen, cfg config, problem string) (result, time.Duration, error) {
	// defer は登録と逆の順に実行される。
	// 先に cancel() で表示のゴルーチンに終わりを伝え、それから wg.Wait() で終了を待つ。
	var wg sync.WaitGroup
	defer wg.Wait()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	start := time.Now()
	s.scr.Clear()
	text := []rune(problem)
	pb := &ProblemBox{TextBox: s.problem, text: text}
	shown := make(chan struct{})
	wg.Go(func() { pb.Play(ctx, cfg.interval, shown) })

	var (
		i        int              // 次に入力すべき文字の位置
		deadline time.Time        // 時間切れになる時刻
		timeUp   <-chan time.Time // 期限の知らせ。表示し終えるまでは nil
		tick     <-chan time.Time // 残り時間の表示を更新する知らせ。表示し終えるまでは nil
	)
	expired := func() bool {
		return timeUp != nil && !time.Now().Before(deadline)
	}
	showRemaining := func() {
		s.countdown.Clear()
		s.countdown.Puts(fmt.Sprintf("あと%d秒", (time.Until(deadline)+time.Second-1)/time.Second))
	}
	showTimeout := func() {
		s.countdown.Clear()
		s.countdown.Puts("時間切れ！")
	}

	for {
		select {
		case <-ctx.Done():
			return interrupted, 0, nil

		case <-shown:
			shown = nil
			deadline = time.Now().Add(cfg.limit)
			timer := time.NewTimer(cfg.limit)
			defer timer.Stop()
			timeUp = timer.C
			ticker := time.NewTicker(cfg.tick)
			defer ticker.Stop()
			tick = ticker.C
			showRemaining()

		case <-timeUp:
			showTimeout()
			return timeout, 0, nil

		case <-tick:
			if expired() {
				showTimeout()
				return timeout, 0, nil
			}
			showRemaining()

		case ev := <-keys:
			if ev.err != nil {
				return interrupted, 0, ev.err
			}
			if expired() {
				showTimeout()
				return timeout, 0, nil
			}
			s.scr.Bell()
			if ev.r == keyCtrlC {
				return interrupted, 0, nil
			}
			isEnter := ev.r == keyEnter || ev.r == '\n'
			if isEnter {
				s.echo.Puts("[Enter]")
			} else {
				s.echo.PutRune(ev.r)
			}
			switch {
			case i < len(text) && ev.r == text[i]:
				i++
			case i == len(text) && isEnter:
				return success, time.Since(start), nil
			default:
				return mistake, 0, nil
			}
		}
	}
}

// waitEnter は Enter が押されるまで待ち、true を返す。
// Ctrl-C が押されたか ctx がキャンセルされたら false を返す。Enter 以外のキーは読み捨てる。
func waitEnter(ctx context.Context, keys <-chan keyEvent) (bool, error) {
	for {
		select {
		case <-ctx.Done():
			return false, nil
		case ev := <-keys:
			switch {
			case ev.err != nil:
				return false, ev.err
			case ev.r == keyCtrlC:
				return false, nil
			case ev.r == keyEnter || ev.r == '\n':
				return true, nil
			}
		}
	}
}

// session は problems を順に出題し、1問ごとの記録を返す。
// 中断されたら、そこまでの記録を返す。入力が読めなくなったときは、そのエラーも返す。
func session(ctx context.Context, keys <-chan keyEvent, s *screen, cfg config, problems []string, logger *slog.Logger) ([]Record, error) {
	var records []Record
	for n, problem := range problems {
		res, elapsed, err := play(ctx, keys, s, cfg, problem)
		logger.Info("問題を終えた", "no", n+1, "result", res, "millis", elapsed.Milliseconds())
		records = append(records, Record{
			Date:    time.Now(),
			Problem: problem,
			Result:  res,
			Millis:  elapsed.Milliseconds(),
		})
		if err != nil || res == interrupted {
			return records, err
		}
		msg := res.String()
		if res == success {
			msg += fmt.Sprintf(" %.1f秒", elapsed.Seconds())
		}
		s.msg.Clear()
		s.msg.Puts(msg)
		if n == len(problems)-1 {
			break
		}
		s.msg.Puts(" Enter で次の問題へ（Ctrl-C で終了）")
		next, err := waitEnter(ctx, keys)
		if err != nil || !next {
			return records, err
		}
	}
	return records, nil
}
