package main

import (
    "time"
    "bufio"
    "os"
    "os/exec"
    "./textbox"
)

const text = "Go言語は、Googleが開発した新しいプログラミング言語です。"

// --- ProblemBox ---
// 問題文を0.5秒ごとに1文字ずつ表示するデータ型．
type ProblemBox struct {
    *textbox.TextBox
    text []rune
}

// 位置，大きさ，表示する問題文を指定してProblemBoxを生成する．
func New(x,y,w,h int, s string) (pb *ProblemBox) {
    return &ProblemBox{textbox.New(x,y,w,h),[]rune(s)}
}

// 問題文を0.5秒ごとに表示する．
func (pb *ProblemBox) Play() {
    pb.Clear()
    for i:= 0; i < len(pb.text); i++ {
        pb.PutRune(pb.text[i])
        time.Sleep(5e8)
    }
    pb.Puts("[Enter]")
}

// --- ProblemBox end ---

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

    textslice := []rune(text)

    t1 := New(3,3,70,4, text)
    go t1.Play()

    t2 := textbox.New(3,8,70,4)
    t3 := textbox.New(3,13,70,4)

    keyin := bufio.NewReader(os.Stdin)
    for i:=0; i < len(textslice)+1; i++ {
        c,_,_:= keyin.ReadRune()
        if c == '\n' {
            t2.Puts("[Enter]")
        } else {
            t2.PutRune(c)
        }
        if c == '\n' && i == len(textslice) {
            t3.Puts("おめでとう！ 成功です．")
            break
        } else if i < len(textslice) && c != textslice[i]  || c != '\n' && i == len(textslice) {
        // 途中で間違えた || 最後に[Enter]以外の文字を押した
            t3.Puts("残念でした．キーが違います．")
            break
        }
    }
}
