package main

import (
    "time"
    "bufio"
    "os"
    "strconv"
    "os/exec"
    "./textbox"
)

const text = "Go言語はGoogleが開発した新しいプログラミング言語です．"

// --- ProblemBox ---
// 問題文を0.5秒ごとに1文字ずつ表示するデータ型．
type ProblemBox struct {
    *textbox.TextBox
    text []rune
}

// 位置，大きさ，表示する問題文を指定してProblemBoxを生成する．
func NewPB(x,y,w,h int, s string) (pb *ProblemBox) {
    return &ProblemBox{textbox.New(x,y,w,h),[]rune(s)}
}

// 問題文を0.5秒ごとに表示する．
// 問題文をすべて表示したら，チャネルendにtrueを送信し終了する．
func (pb *ProblemBox) Play(end chan bool) {
    pb.Clear()
    for i:= 0; i < len(pb.text); i++ {
        pb.PutRune(pb.text[i])
        time.Sleep(5e8)
    }
    pb.Puts("[Enter]")
    end <- true
}

// --- ProblemBox end ---

// --- InputBox ------------------------------------------------------
// キーボード入力された文字を表示し，入力された文字と問題文を比較し，正誤判定するデータ型．
type InputBox struct {
    *textbox.TextBox
    text []rune
}

// 位置，大きさ，問題文を指定してInputBoxを生成する．
func NewIB(x,y,w,h int, s string) (ib *InputBox) {
    return &InputBox{textbox.New(x,y,w,h),[]rune(s)}
}

// 入力された文字を表示する．
// 問題文と異なる文字が入力されたら，チャネルendにfalseを送信し終了する．
// 問題文が正しく入力されたら，チャネルendにtrueを送信し終了する．
func (ib *InputBox) Play(end chan bool) {
    keyin := bufio.NewReader(os.Stdin)
    stdout := bufio.NewWriter(os.Stdout)
    PLAY: for i:=0; i < len(ib.text)+1; i++ {
        c,_,_:= keyin.ReadRune()
        stdout.WriteByte('\a')  // ベルを鳴らす
        stdout.Flush() // 出力バッファをフラッシュ(直ぐにベルを鳴らす)
        if c == '\n' {
            ib.Puts("[Enter]")
        } else {
            ib.PutRune(c)
        }
        if c == '\n' && i == len(ib.text) {
            end <- true
            break PLAY
        } else if i < len(ib.text) && c != ib.text[i]  || c != '\n' && i == len(ib.text) {
        // 途中で間違えた || 最後に[Enter]以外の文字を押した
            end <- false
            break PLAY
        }
    }
}

// --- InputBox end --------------------------------------------------

// --- CountdownBox --------------------------------------------------
// 5秒前から1秒ごとにカウントダウンしながら残り秒数を表示するデータ型
type CountdownBox struct {
    *textbox.TextBox
    count int
}

// 位置，大きさを指定してCountdownBoxを生成する．
func NewCB(x,y,w,h,count int) (cb *CountdownBox) {
    return &CountdownBox{textbox.New(x,y,w,h),count}
}

// 5秒前から1秒ごとにカウントダウンしながら残り秒数を表示する．
// 残り時間が0になったら，チャネルendにtrueを送信して終了する．
func (cb *CountdownBox) Play(end chan bool) {
    PLAY: for {
        cb.Clear()
        if cb.count == 0 {
            cb.Puts("時間切れ！")
            end <- true
            break PLAY
        }
        cb.Puts("あと"+strconv.Itoa(cb.count)+"秒")
        cb.count--
        time.Sleep(1e9)
    }
}

// --- CoundownBox End ------------------------------------------------

func main() {
    cmd := exec.Command("stty")
    cmd.Args = []string {"stty", "-echo", "cbreak"}
    cmd.Stdin = os.Stdin
    cmd.Run()
    defer func() {
        cmd = exec.Command("stty")
        cmd.Args = []string {"stty", "sane", "erase", "^H"}
        cmd.Stdin = os.Stdin
        cmd.Run()
    }()

    textbox.Clear()

    pb := NewPB(3,3,70,4, text)
    endPB := make(chan bool)
    go pb.Play(endPB)

    ib := NewIB(3,8,70,4, text)
    endIB := make(chan bool)
    go ib.Play(endIB)

    cb := NewCB(3,18,70,1,5)
    endCB := make(chan bool)

    mb := textbox.New(3,13,70,4)

    MAIN: for {
        select {
        case <- endPB:
            go cb.Play(endCB)
        case success := <- endIB:
            if success {
                mb.Puts("おめでとう！ 成功です．")
            } else {
                mb.Puts("残念でした．キーが違います．")
            }
            break MAIN
        case <- endCB:
            mb.Puts("残念でした．時間切れです．")
            break MAIN
        }
    }
}
