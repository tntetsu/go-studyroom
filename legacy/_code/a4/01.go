package main
import (
    "text/template"
    "net/http"
    "fmt"
    "log"
)
func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Println("hello")
    w.Header().Set("Content-Type", "text/html") // content-typeの指定
    t := template.Must(template.ParseFiles("hello1.html"))
    err := t.Execute(w, r.FormValue("who"))
    if err != nil {
        fmt.Println(err.Error())
    }
}
func main() {
    http.HandleFunc("/", helloHandler)
    log.Fatal(http.ListenAndServe(":10080",nil))
}
