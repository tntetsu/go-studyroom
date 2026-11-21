package main
import "fmt"
const English = 0
const Japanese = 1
const Esperanto = 2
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
    case English:
        m.hello = "Hello, World!"
    case Japanese:
        m.hello = "こんにちは、世界。"
    case Esperanto:
        m.hello = "Bonan tagon"
    }
}
func main() {
    m := new(MultilingalHello)
    m.SayHello()
    m.SetHello("Hello, World!")
    m.SayHello()
    m.SetLanguage(Japanese)
    m.SayHello()
    m.SetLanguage(English)
    m.SayHello()
    m.SetLanguage(Esperanto)
    m.SayHello()
    m.HelloWorld.SayHello()
}
