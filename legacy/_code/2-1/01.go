package main
import "fmt"
type HelloWorld struct {
    hello string
}
func (h *HelloWorld) SayHello() {
    fmt.Printf(h.hello+"\n")
}
func (h *HelloWorld) SetHello(hello string) {
    h.hello = hello
}
func main() {
    h := new(HelloWorld) // newでHelloWorld型のオブジェクトを生成
    h.SayHello() // h.helloは""に初期化されるので何も表示されない
    h.SetHello("Hello, World!") // 文字列"Hello, World!"のセット
    h.SayHello() // セットした文字列"Hello, World!"が表示される
}
