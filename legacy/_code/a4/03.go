package main
import (
    "text/template"
    "net/http"
    "fmt"
    "log"
)
func handler(w http.ResponseWriter, r *http.Request) {
    fmt.Println("hello")
    w.Header().Set("Content-Type", "text/html")  //***
    t := template.Must(template.ParseFiles("hello2.html"))
    err := t.Execute(w, map[string] string{"Hello": r.FormValue("lang"), "Who": r.FormValue("who")})
    if err != nil {
        fmt.Println(err.Error())
    }
}
func main() {
    http.HandleFunc("/", handler)
    log.Fatal(http.ListenAndServe(":10080",nil))
}
