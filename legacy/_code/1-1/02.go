package main
import "fmt"
func SayHello(lang int) (s string) {
    if lang == 0 {
        s = "Hello, World!"
    } else if lang == 1 {
        s = "こんにちは世界。"
    } else if lang == 2 {
        s = "Bonan tagon"
    } else {
        s = "何語で言えばいいの？"
    }
    return
}
func main() {
    fmt.Printf(SayHello(0)+"\n")
    fmt.Printf(SayHello(1)+"\n")
    fmt.Printf(SayHello(2)+"\n")
    fmt.Printf(SayHello(3)+"\n")
}
