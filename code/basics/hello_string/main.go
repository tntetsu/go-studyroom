// hello_string は、string をもとにした型 HelloWorld に設定したあいさつを表示する。
package main

import "fmt"

// HelloWorld は string をもとにした型。構造体でなくてもメソッドを定義できる。
type HelloWorld string

// SetHello はあいさつの文字列を設定する。
func (h *HelloWorld) SetHello(hello string) {
	*h = HelloWorld(hello) // 型変換（Go に「キャスト」はなく、変換と呼ぶ）
}

// SayHello はあいさつを表示する。
// 値を読むだけなら値レシーバでもよいが、同じ型のメソッドはレシーバを
// ポインタか値のどちらかにそろえるのが Go の慣習なので、ポインタにそろえる。
func (h *HelloWorld) SayHello() {
	fmt.Println(string(*h))
}

func main() {
	h1 := new(HelloWorld)
	h1.SayHello() // "" なので空行
	h1.SetHello("Hello, World!")
	h1.SayHello()

	h2 := HelloWorld("こんにちは、世界。") // 文字列を HelloWorld 型に変換
	h2.SayHello()

	var h3 HelloWorld
	h3.SetHello("Bonan tagon")
	h3.SayHello()
}
