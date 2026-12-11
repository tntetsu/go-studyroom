// leak は、ゴルーチンが送信したまま止まる「ゴルーチンリーク」を起こし、
// Go 1.27 の goroutineleak プロファイルで、止まったゴルーチンを表示する。
//
// タイピングゲームの判定を、2つのゴルーチンと2つのチャネルで行う形にしている。
// 問題文の表示が終わる前に入力を間違えると、judgeLeaky は表示のゴルーチンを
// 待たずに戻るので、表示のゴルーチンは受け取る相手のいないチャネルに送信しようとして、
// そのまま止まる。judge はそれを直したもの。
package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strings"
	"sync"
	"time"
)

// judgeLeaky は、問題文の表示と入力の判定をそれぞれゴルーチンで動かし、
// 入力が正しかったかどうかを返す。どちらのゴルーチンも、終わったことを
// バッファなしのチャネルに送信して知らせる。
//
// 誤り: 入力の判定が先に終わると、ここで戻ってしまう。そのあと表示を終えた
// ゴルーチンが endShow に送信すると、受け取る相手がいないので永久に止まる。
func judgeLeaky(show, typing time.Duration) bool {
	endShow := make(chan bool)
	endType := make(chan bool)
	go func() {
		time.Sleep(show) // 問題文を表示しているあいだ
		endShow <- true
	}()
	go func() {
		time.Sleep(typing) // 入力しているあいだ
		endType <- false   // 入力を間違えた
	}()
	for {
		select {
		case <-endShow:
			// 問題文を表示し終えた。ゲームなら、ここで制限時間のカウントダウンを始める
		case ok := <-endType:
			return ok
		}
	}
}

// judge は judgeLeaky を直したもの。
//
//   - 表示を終えたことは、送信ではなくチャネルの close で知らせる。
//     close は受け取る相手がいなくても止まらない。
//   - どちらのゴルーチンも、時間がたつのを time.Sleep ではなく select で待ち、
//     ctx.Done() も一緒に待つ。取り消されれば、待っている途中でもやめられる。
//   - 入力のゴルーチンは、送信するときにも ctx.Done() を select で待つ。
//   - judge から戻るときは、cancel() で両方のゴルーチンに終わりを伝え、
//     wg.Wait() で両方が終わるのを待つ。judge から戻ったあとに、
//     judge が起動したゴルーチンが残らない。
func judge(ctx context.Context, show, typing time.Duration) bool {
	var wg sync.WaitGroup
	defer wg.Wait() // defer は登録と逆の順に実行されるので、cancel() のあとで待つ
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	shown := make(chan struct{})
	endType := make(chan bool)
	wg.Go(func() {
		select {
		case <-time.After(show): // 問題文を表示しているあいだ
			close(shown)
		case <-ctx.Done(): // 判定が終わったので、表示をやめる
		}
	})
	wg.Go(func() {
		select {
		case <-time.After(typing): // 入力しているあいだ
		case <-ctx.Done(): // 判定が終わったので、入力をやめる
			return
		}
		select {
		case endType <- false:
		case <-ctx.Done():
		}
	})
	for {
		select {
		case <-shown:
			shown = nil // close したチャネルは何度でも受信できるので、以後は選ばれないようにする
		case ok := <-endType:
			return ok
		}
	}
}

// printLeaks は goroutineleak プロファイルを取り、止まったまま残ったゴルーチンの数と、
// それぞれが止まっている関数と位置（ファイル名と行番号）を表示する。
func printLeaks() {
	var buf bytes.Buffer
	// プロファイルを書き出すときに、ガベージコレクタを使って止まったゴルーチンを探す。
	if err := pprof.Lookup("goroutineleak").WriteTo(&buf, 1); err != nil {
		fmt.Println("プロファイルを取れません:", err)
		return
	}
	sc := bufio.NewScanner(&buf)
	for sc.Scan() {
		line := sc.Text()
		if total, ok := strings.CutPrefix(line, "goroutineleak profile: total "); ok {
			fmt.Println("止まったまま残ったゴルーチン:", total)
			continue
		}
		// スタックの行は「#	アドレス	関数名+オフセット	ファイル:行」の形
		f := strings.Split(line, "\t")
		if len(f) == 4 && f[0] == "#" {
			name, _, _ := strings.Cut(f[2], "+")
			fmt.Printf("  %s (%s)\n", name, filepath.Base(f[3]))
		}
	}
}

func main() {
	const (
		show   = 50 * time.Millisecond // 問題文の表示にかかる時間
		typing = 10 * time.Millisecond // 入力を間違えるまでの時間（表示より早い）
	)
	if len(os.Args) > 1 && os.Args[1] == "-fixed" {
		fmt.Println("judge の結果:", judge(context.Background(), show, typing))
	} else {
		fmt.Println("judgeLeaky の結果:", judgeLeaky(show, typing))
	}
	time.Sleep(2 * show) // 表示のゴルーチンが送信（または close）するまで待つ
	printLeaks()
}
