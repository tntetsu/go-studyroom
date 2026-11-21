package main
import "fmt"
func main() {
    a := [5]int{5,7,9,3,1}
    sum := 0
    for i:=0; i < len(a); i++ {
        sum += a[i]
    }
    fmt.Printf("合計 = %d\n", sum)
}
