package main
import "./textbox"
func main() {
    textbox.Clear()
    t1 := textbox.New(3,3,70,4)
    t1.Puts("The Go programming language is an open source project.”)
    t2 := textbox.New(3,8,70,4)
    t2.Putc('X')
    t2.PutRune('ご')
    t3 := textbox.New(3,13,70,4)
    t3.Puts("日本語も大丈夫")
}
