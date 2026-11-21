package main
import "fmt"
type HelloWorld string
func (h *HelloWorld) SayHello() {
    fmt.Printf(string(*h)+"\n")
}
func (h *HelloWorld) SetHello(hello string) {
    *h = HelloWorld(hello)
}
func main() {
    h1 := new(HelloWorld) // newでHelloWorld型のオブジェクトを生成
    h1.SayHello() // h1は""に初期化されるので何も表示されない
    h1.SetHello("Hello, World!") // 文字列のセット
     h1.SayHello() // セットした文字列が表示される
    h2 := HelloWorld("こんにちは、世界。") // 文字列をHelloWorld型にキャスト
    h2.SayHello() // その文字列を表示
    var h3 HelloWorld
    h3.SayHello()
    h3.SetHello("Bonan tagon")
    h3.SayHello()
}
