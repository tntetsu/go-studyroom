// funcs は、関数型と関数リテラル（クロージャ）を「離散曲線の描画」で練習する。
//
// Enter キーを押すごとに次の曲線を描く。
//
// 気をつけていること:
//   - 描画を端末から切り離した（canvas.go の説明を参照）。
//   - y = x^2/20 - x/2 + 4 などを浮動小数点で計算して int に変換すると、
//     丸め誤差で、整数になるはずの値が 3.9999… となり 3 に切り捨てられる
//     おそれがある。分母を払って整数だけで計算する。
//   - キー入力のエラー（入力の終わりなど）を調べる。
package main

import (
	"bufio"
	"fmt"
	"os"
)

// f0 は普通の関数。関数の名前は、その関数を値として表す。
func f0(x int) int { return x }

// curve は描く曲線。ラベルと関数の組。
type curve struct {
	label string
	f     func(int) int
}

// curves は描く曲線の一覧を返す。
func curves() []curve {
	f1 := func(x int) int { return x + 3 } // 関数リテラルを変数に代入
	list := []curve{
		{"y = x+3", f1},
		{"y = x/3", func(x int) int { return x / 3 }},
		// x^2/20 - x/2 + 4 = (x^2 - 10x + 80) / 20
		{"y = x^2/20-x/2+4", func(x int) int { return (x*x - 10*x + 80) / 20 }},
		{"y = (x^3-60x^2+900x)/200", func(x int) int { return (x*x*x - 60*x*x + 900*x) / 200 }},
		{"y = x", f0}, // 普通の関数も同じ型の値として渡せる
	}

	// クロージャは「変数そのもの」を覚えている（値のコピーではない）。
	// divide と divideBy4 は同じ変数 d を参照するので、d を変えると両方の結果が変わる。
	// この性質を使えば、1つの関数リテラルで d を変えながら y = x/2 と y = x/4 を描けるが、
	// 分かりにくいので、ここでは「引数から関数を作る関数」で、それぞれ別の関数を作る。
	divideBy := func(d int) func(int) int {
		return func(x int) int { return x / d } // この関数は、作られたときの d を覚えている
	}
	for _, d := range []int{2, 3, 4} {
		list = append(list, curve{fmt.Sprintf("y = x/%d", d), divideBy(d)})
	}
	return list
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var c Canvas
	list := curves()
	for i, cv := range list {
		c.Clear()
		c.Label(cv.label)
		c.Draw(cv.f)               // 関数を引数として渡す
		fmt.Print("\x1b[2J\x1b[H") // 画面を消して、カーソルを左上へ
		fmt.Print(c.String())
		if i == len(list)-1 {
			break
		}
		fmt.Print("Enter キーで次へ（Ctrl-D で終了）")
		if _, err := in.ReadString('\n'); err != nil {
			fmt.Println()
			return // 入力の終わり
		}
	}
}
