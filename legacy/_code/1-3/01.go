package main
import "fmt"
func main() {
    var a [5]int
    a = [5]int{5,7,9,3,1}
    var sum int
    sum = 0
    var i int
    for i=0; i < len(a); i++ {
        sum += a[i]
    }
    fmt.Printf("合計 = %d\n", sum)
}
