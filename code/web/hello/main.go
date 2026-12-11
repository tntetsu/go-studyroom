// hello は、アクセスすると「こんにちは，世界！」と URL のパスを表示する Web サーバ。
//
// 起動して http://localhost:8080/abc を開くと「こんにちは，世界！ abc」と表示される。
//
// 気をつけていること:
//   - 待ち受けるアドレスは -addr フラグで指定でき、既定値は localhost:8080。
//     ":8080"（すべてのネットワークインターフェース）ではなく localhost にして、
//     練習用のサーバをほかのコンピュータに公開しない。
//   - fmt.Fprintf(w, "...%s", パス) はそのままだと HTML として解釈されうるので、
//     Content-Type を text/plain にする。
//   - http.HandleFunc（パッケージ全体で共有される http.DefaultServeMux に登録する）ではなく、
//     http.NewServeMux で作ったマルチプレクサに登録する。どのハンドラが登録されているかが
//     このファイルだけで分かり、ほかのパッケージが登録したハンドラが混ざらない。
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "こんにちは，世界！ %s", r.URL.Path[1:]) // 先頭の / を除いたパス
}

func main() {
	addr := flag.String("addr", "localhost:8080", "待ち受けるアドレス")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", helloHandler)
	log.Printf("http://%s/ で待ち受けます", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
