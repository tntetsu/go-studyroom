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
type MultilingalHello struct {
    HelloWorld
    lang int
}
func (m *MultilingalHello) SetLanguage(lang int) {
    m.lang = lang
    switch lang {
    case 0:
        m.hello = "Hello, World!"
    case 1:
        m.hello = "こんにちは、世界。"
    case 2:
        m.hello = "Bonan tagon"
    }
}
func main() {
    m := new(MultilingalHello)
    m.SayHello() // HelloWorldのメソッドSayHello，SetHelloをそのまま使える（継承のように）
    m.SetHello("Hello, World!")
    m.SayHello()
    m.SetLanguage(1) // もちろん新たに定義したメソッドも使える
    m.SayHello()
    m.SetLanguage(0)
    m.SayHello()
    m.SetLanguage(2)
    m.SayHello()
    m.HelloWorld.SayHello() // HelloWorldのメソッドを明示的に呼び出すこともできる
}
