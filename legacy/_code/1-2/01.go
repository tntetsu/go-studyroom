package main
import "fmt"
func SayHello(lang int) (s string) {
    switch lang {
    case 0:
        s = "Hello, World!"
    case 1:
        s = "こんにちは世界。"
    case 2:
        s = "Bonan tagon"
    default:
    s = "何語で言えばいいの？"
    }
return
}
func main() {
    fmt.Printf(SayHello(0)+"\n")
    fmt.Printf(SayHello(1)+"\n")
    fmt.Printf(SayHello(2)+"\n")
    fmt.Printf(SayHello(100)+"\n")
}
