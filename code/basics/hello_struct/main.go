// hello_struct は、構造体 HelloWorld に設定したあいさつを表示する。
//
// HelloWorld の値は、new、複合リテラル、変数の宣言の3通りの方法で作る。
package main

import "fmt"

// HelloWorld はあいさつの文字列を保持する。
type HelloWorld struct {
	hello string // 小文字で始まるので、パッケージの外からは見えない
}

// SetHello はあいさつの文字列を設定する。
// フィールドを書き換えるので、レシーバはポインタ（*HelloWorld）にする。
func (h *HelloWorld) SetHello(hello string) {
	h.hello = hello
}

// Hello はあいさつの文字列を返す。
func (h *HelloWorld) Hello() string {
	return h.hello
}

// SayHello はあいさつを表示する。
func (h *HelloWorld) SayHello() {
	fmt.Println(h.hello)
}

func main() {
	h1 := new(HelloWorld) // new はゼロ値で初期化した HelloWorld へのポインタを返す
	h1.SayHello()         // hello は "" なので空行が表示される
	h1.SetHello("Hello, World!")
	h1.SayHello()

	h2 := &HelloWorld{hello: "こんにちは、世界。"} // 複合リテラルで初期化
	h2.SayHello()

	var h3 HelloWorld // 変数（ポインタでない）でも、
	h3.SetHello("Bonan tagon")
	h3.SayHello() // ポインタレシーバのメソッドを呼べる（&h3 に読み替えられる）
}
