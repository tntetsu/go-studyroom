// routing は、URL によって処理を振り分ける Web サーバ。
//
//	/J          「こんにちは，世界！」
//	/E          「Hello, World!」
//	/R/...      /J へリダイレクト
//	/fixed/...  -dir で指定したディレクトリ（既定値は public）の中の fixed の中身を表示
//	/hello/名前 「こんにちは，名前さん！」（Go 1.22 のパターン）
//	それ以外     404 Not Found
//
// 書き方の要点:
//   - http.HandleFunc（全体で共有される DefaultServeMux）ではなく、
//     http.NewServeMux で自分のマルチプレクサを作る。テストしやすく、
//     他のパッケージが DefaultServeMux に登録したハンドラが混ざらない。
//   - Go 1.22 から、パターンに HTTP メソッド（"GET /J"）と
//     ワイルドカード（"/hello/{name}"）を書けるようになった。
//   - /R/ のリダイレクトは 302（一時的な移動）にする。301（恒久的な移動）は
//     ブラウザに記憶されるので、練習中に行き先を変えると反映されなくなる。
//   - /fixed/ で公開するのは public ディレクトリだけにする（実行ディレクトリ全体を公開しない）。
//     http.FileServerFS は URL のパスをそのまま public の中のパスとして探すので、
//     /fixed/hello.txt は public/fixed/hello.txt になる。
//   - ディレクトリは os.OpenRoot（Go 1.24 以降）で開き、外を指すシンボリックリンクをたどらない。
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
)

func newMux(public fs.FS) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /J", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "こんにちは，世界！")
	})
	mux.HandleFunc("GET /E", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "Hello, World!")
	})
	mux.Handle("/R/", http.RedirectHandler("/J", http.StatusFound))
	mux.Handle("GET /fixed/", http.FileServerFS(public))
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "こんにちは，%sさん！", r.PathValue("name")) // {name} の部分を取り出す
	})
	return mux
}

func main() {
	addr := flag.String("addr", "localhost:8080", "待ち受けるアドレス")
	dir := flag.String("dir", "public", "/fixed/ で公開するファイルを置くディレクトリ")
	flag.Parse()

	root, err := os.OpenRoot(*dir) // プログラムが終わるまで使うので閉じない
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("http://%s/J で待ち受けます", *addr)
	log.Fatal(http.ListenAndServe(*addr, newMux(root.FS())))
}
