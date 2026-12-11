// add は、/add/2/3 のような URL にアクセスすると、2つの整数の和を返す Web サーバ。
// 第17回の演習1の解答例。
//
//	GET /add/{a}/{b}  a と b の和を表示する。整数でなければ 400 Bad Request
//
// 起動して http://localhost:8080/add/2/3 を開くと「5」と表示される。
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

// addHandler は、パスの {a} と {b} を整数として読み、その和を返す。
func addHandler(w http.ResponseWriter, r *http.Request) {
	a, errA := strconv.Atoi(r.PathValue("a"))
	b, errB := strconv.Atoi(r.PathValue("b"))
	if errA != nil || errB != nil {
		http.Error(w, "整数を指定してください", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, a+b)
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /add/{a}/{b}", addHandler)
	return mux
}

func main() {
	addr := flag.String("addr", "localhost:8080", "待ち受けるアドレス")
	flag.Parse()

	log.Printf("http://%s/add/2/3 で試せます", *addr)
	log.Fatal(http.ListenAndServe(*addr, newMux()))
}
