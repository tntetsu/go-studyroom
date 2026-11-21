package main
import "fmt"
func SayHello(lang int) string {
    if lang == 0 {
        return "Hello, World!"
    } else if lang == 1 {
        return "こんにちは世界。"
    } else if lang == 2 {
        return "Bonan tagon"
    }
    return "何語で言えばいいの？"
}
func main() {
    fmt.Printf(SayHello(0)+"\n")
    fmt.Printf(SayHello(1)+"\n")
    fmt.Printf(SayHello(2)+"\n")
    fmt.Printf(SayHello(3)+"\n")
}
