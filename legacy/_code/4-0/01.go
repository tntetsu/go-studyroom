package main
import (
    "time"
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
    pb.Puts("[Enter]");
}

// --- ProblemBox end ---

func main() {
    textbox.Clear()

    t1 := New(3,3,70,4, text)
    t1.Play()
 }
