package main
import (
    "fmt"
    "net/http"
    "log"
)

func helloJHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "こんにちは，世界！")
}

func helloEHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, World!")
}

func main() {
    http.HandleFunc("/J", helloJHandler)
    http.HandleFunc("/E", helloEHandler)
    http.Handle("/fixed/", http.FileServer(http.Dir(".")))
    http.Handle("/R/", http.RedirectHandler("/J", 301))
    log.Fatal(http.ListenAndServe(":10080",nil))
}
