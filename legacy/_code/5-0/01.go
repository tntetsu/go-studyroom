package main

import (
    "time"
    "bufio"
    "os"
    "./textbox"
)

const text = "The Go programming language is an open source project to make programmers more productive."

// --- ProblemBox ---
// 問題文を0.5秒ごとに1文字ずつ表示するデータ型．
type ProblemBox struct {
    *textbox.TextBox
    text string
}

// 位置，大きさ，表示する問題文を指定してProblemBoxを生成する．
func New(x,y,w,h int, s string) (pb *ProblemBox) {
    return &ProblemBox{textbox.New(x,y,w,h),s}
}

// 問題文を0.5秒ごとに表示する．
func (pb *ProblemBox) Play() {
    pb.Clear()

    for i:= 0; i < len(pb.text); i++ {
        pb.Putc(pb.text[i])
        time.Sleep(5e8)
    }
    pb.Puts("[Enter]"); // 全て表示したら，最後に[Enter]と表示する．
}

// --- ProblemBox end ---

func main() {
    textbox.Clear()

    t1 := New(3,3,70,4, text)
    go t1.Play()

    t2 := textbox.New(3,8,70,4)
    keyin := bufio.NewReader(os.Stdin)
    for {
        c,_:= keyin.ReadByte()  // 標準入力から1文字読み込む(ASCII文字のみ可)
        if c == '\n' {  // [Enter]キーが押されたら終了
            break
        }
        t2.Putc(c)
    }
}
