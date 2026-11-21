/*
textboxパッケージは，VT100互換のキャラクタ端末上の矩形領域にテキストを表示するライブラリです．TextBoxは，キャラクタ端末上の矩形領域にテキストを表示する抽象データ型です．生成，領域の移 動，領域のクリア，領域への文字の挿入，領域への文字列の挿入の機能を持ちます．パッケージには，型TextBoxのほかに，ディスプレー画面全体をクリアする関数，ディスプレー上の位置を指定してカ ーソルを移動する関数が定義されています．ディスプレー中の位置や，矩形領域中の位置は左上を原点(0,0)とする座標で指定します．1行1カラ ム目が(0,0)，n行mカラム目が(m-1,n-1)です．
*/
package textbox
import  "fmt"

const esc = 0x1B

type TextBox struct {
        x,y,w,h int     // 位置と大きさ
        cx,cy int       // TextBox中のカーソルの位置
}

// ディスプレー上の位置が(x,y)で，大きさがw列h行のTextBoxを生成する．カーソル位置を(0,0)とする．
// 位置はディスプレーの大きさ未満でなければならない． （0 ＜= x ＜ W, 0＜= y ＜ H)
// ディスプレーの大きさ(H,W)内に収まる位置と大きさでなければならない． (0 ＜ w+x ＜=W, 0＜ h+y ＜= H)
func New(x, y, w, h int) (tb* TextBox) {
        tb = &TextBox{x,y,w,h,0,0}
        return
}

// カーソルをテキストボックス内のx列y行へ移動する．
// x,yはtbの大きさ(w,h)未満でなければならない． （0 ＜= x ＜ W, 0＜= y ＜ H)
func (tb *TextBox) Move(x int, y int) {
        tb.cx = x
        tb.cy = y
        fmt.Printf("%c[%d;%dH", esc, tb.y+tb.cy+1, tb.x+tb.cx+1)
}

// テキストボックスをクリアする（空白文字で埋める）．
// カーソルは(0,0)に移動する．
func (tb *TextBox) Clear() {
        s := make([]byte,tb.w)
        for i:=0; i< tb.w; i++ {
                s[i] = ' '
        }
        for i:=0; i < tb.h; i++ {
                fmt.Printf("%c[%d;%df%s", esc, tb.y+i+1, tb.x+1, string(s))
        }
        tb.Move(0,0)
}

// カーソル位置に文字c（ASCII文字）を表示する．
// カーソルは次のカラムへ移動する
//   行末なら自動的に改行し先頭カラムへ移動する．
//   最終行の行末なら先頭行先頭カラムへ移動する．
func (tb *TextBox) Putc(c byte) {
        fmt.Printf("%c[%d;%df%c", esc, tb.y+tb.cy+1, tb.x+tb.cx+1, c)
        tb.Move((tb.cx+1)%tb.w,(tb.cy+(tb.cx+1)/tb.w)%tb.h)
        Move(0,999) // カーソルを目立たない位置へ
}

// カーソル位置に文字c（UTF-8エンコードされたUnicode文字，日本語可）を表示する．
//   文字が2カラム占める場合は，1カラムだけtbの領域からはみ出る．
// カーソルは次のカラムへ移動する．
func (tb *TextBox) PutRune(c rune) {
        fmt.Printf("%c[%d;%df%c", esc, tb.y+tb.cy+1, tb.x+tb.cx+1, c)
        col := 1
        if c > 0x7F {col = 2}  // ASCIIコードより大きなコードは2カラム占めるとしている（手抜きです^^;）
        tb.Move((tb.cx+col)%tb.w,(tb.cy+(tb.cx+col)/tb.w)%tb.h)
        Move(0,999) // カーソルを目立たない位置へ
}

// カーソル位置に文字列を表示する（日本語可）．
// カーソルは文字列を表示した次のカラムへ移動する．
// 文字列内では改行されない．（手抜き ^^;）
func (tb *TextBox) Puts(s string) {
        fmt.Printf("%c[%d;%df%s", esc, tb.y+tb.cy+1, tb.x+tb.cx+1, s)
        col := 0
        for _,e := range []rune(s) {
                if e > 0x7F {col += 2} else {col++}
        }
        tb.Move((tb.cx+col)%tb.w,(tb.cy+(tb.cx+col)/tb.w)%tb.h)
        Move(0,999) // カーソルを目立たない位置へ
}

// ディスプレー上の指定された位置にカーソルを移動する．
// y+1行 x+1カラムにカーソルを移動．
// x,yはディスプレーの大きさ(W,H)未満でなければならない． （0 ＜= x ＜ W, 0＜= y ＜ H)
func Move(x int, y int) {
        fmt.Printf("%c[%d;%dH", esc, y+1, x+1)
}

// 画面全体をクリアする．
func Clear() {
        fmt.Printf("%c[2J", esc)
}
