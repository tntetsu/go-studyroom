package main
import (
     "time"
    "bufio"
    "os"
    "./textbox"
)
const text = "Go言語は、Googleが開発した新しいプログラミング言語です。"
// --- ProblemBox ---
// 問題文を0.5秒ごとに1文字ずつ表示するデータ型．
type ProblemBox struct {
    *textbox.TextBox
    text []rune //[変更] string型 → []rune型(UTF8エンコードのユニコードを格納)
}
// 位置，大きさ，表示する問題文を指定してProblemBoxを生成する．
func New(x,y,w,h int, s string) (pb *ProblemBox) {
    return &ProblemBox{textbox.New(x,y,w,h),[]rune(s)} //[変更] string型を[]rune型に変換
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
    textbox.Clear()
    textslice := []rune(text)  //[追加] 問題文の型を変換
    t1 := New(3,3,70,4, text)
    go t1.Play()
    t2 := textbox.New(3,8,70,4)
    t3 := textbox.New(3,13,70,4)
    keyin := bufio.NewReader(os.Stdin)
    for i:=0; i < len(textslice)+1; i++ {
        c,_,_:= keyin.ReadRune();  //[変更] ReadByte()の代わりにReadRune()を使用
        if c == '\n' {
            t2.Puts("[Enter]")
        } else {
            t2.PutRune(c)     //[変更] Putc()の代わりにPutRune()を使用
        }
        if c == '\n' && i == len(textslice) { //[変更] text → textslice
            t3.Puts("おめでとう！ 成功です．")
        break
        } else if i < len(textslice) && c != textslice[i]  || c != '\n' && i == len(textslice) {  //[変更] text → textslice
        // 途中で間違えた || 最後に[Enter]以外の文字を押した
            t3.Puts("残念でした．キーが違います．")
            break
        }
    }
}
