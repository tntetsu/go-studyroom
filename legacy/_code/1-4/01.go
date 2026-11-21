package main
import fmt "fmt"

func main() {
    a := [5]int{5,7,9,3,1}
    sum := 0

    for i,e := range a {
        sum += e
fmt.Printf("a[%d]=%d\n", i, e)
    }
    fmt.Printf("合計：%d\n", sum)
}
