package main
import (
    "os"
    "bufio"
    "./textbox"
)
const (
    W = 40  // カンバスの幅
    H = 20  // カンバスの高さ
)
type Canvas struct {
    *textbox.TextBox
}
// カンバスを生成
func New() (c *Canvas) {
    return &Canvas{textbox.New(0,0,W+3,H+4)}
}
// カンバスをクリア
func (c *Canvas) Clear() {
    // テキストボックスをクリア
    c.TextBox.Clear()
    for i:=0; i < H; i++ {
        c.Move(0,H+1-i)
        c.Putc(uint8(i%10)+48)           // y軸の数を描画
        c.Putc('|')                      // 縦の境界線(左)を描画
        c.Move(W+2,H+1-i)
        c.Putc('|')                      // 縦の境界線(右)を描画
    }
    c.Move(2,1)
    for i:=0; i < W; i++ { c.Putc('-') } // 横の境界線(上)を描画
    c.Move(2,H+2)
    for i:=0; i < W; i++ { c.Putc('-') } // 横の境界線(下)を描画
    c.Move(2,H+3)
    for i:=0; i < W; i++ { c.Putc(uint8(i%10+48)) } // x軸の数を描画
}
// カンバスの1行目にラベルを表示
func (c *Canvas) Label(s string) {
    c.Move(0,0)
    c.Puts(s)
}
// カンバスの座標(x,y)に'*'を表示
func (c *Canvas) Mark(x,y int) {
    if x < 0 || x >= W || y < 0 || y >= H { return }
    c.Move(x+2, H+1-y)
    c.Putc('*')
}
// カンバスに離散曲線 y=f(x) を描画
func (c *Canvas) Draw(f func(int) int) {// 関数型を引数とする関数
    for x := 0; x < W; x++ {
        y := f(x)
        c.Mark(x,y)
    }
}
// f(x) = x
func f0(x int) (int) {return x}
func main() {
    textbox.Clear()                       // 画面全体をクリア
    c := New()                            // カンバスを生成
    in := bufio.NewReader(os.Stdin)       // 標準入力
    c.Clear()                             // カンバスをクリア
    c.Label("y = x+3")                    // ラベルを表示
    var f1 func (x int) (int)             // 関数型の変数の宣言
    f1 = func (x int) (int) {return x+3}  // 関数リテラルを代入
    c.Draw(f1)                            // y=f1(x)を描画
    in.ReadByte()                         // キーボードの押下まで待つ
    c.Clear()
    c.Label("y = x/3")
    f2 := func (x int) (int) {return x/3} // 関数リテラルを代入
    for x:=0; x < W; x++ {
        y := f2(x)                        // 代入した変数で関数呼び出し
        c.Mark(x,y)
    }
    in.ReadByte()
    c.Clear()
    c.Label("y = x^2/20-x/2+4")
    c.Draw(func (x int) (int) {           // 関数リテラルを引数に
        z:=float32(x)
        return int(z*z/20-z/2+4)
    })
    in.ReadByte()
    c.Clear()
    c.Label("y = (x^3-60x^2+900x)/200")
    for x1:=0; x1 < W; x1++ {             // 関数リテラルを直接呼び出す
        y := func (x int) (int) {
            z:=float32(x)
            return int((z*z*z-60*z*z+900*z)/200)
        }(x1)                             // 引数の指定
        c.Mark(x1,y)
    }
    in.ReadByte()
    // 関数を要素とするスライス
    operand := 2
    funcs := [](func(int) int){
        f0,                               // 554行目で定義
        func (x int) (int) {return x/operand},
        f2,                               // 68行目で代入
        func (x int) (int) {return x/operand},
    }
    labels := []string{"y = x","y = x/2","y = x/3","y = x/4"}
    for i:=0; i < len(funcs); i++ {
        c.Clear()
        c.Label(labels[i])
        if i==3 {operand = 4}
        c.Draw(funcs[i])                  // 配列の要素(関数型)を引数に
        if i == len(funcs)-1 {break}
        in.ReadByte()
    }
}
