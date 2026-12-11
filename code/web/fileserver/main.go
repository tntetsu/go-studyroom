// fileserver は、ディレクトリの中身を公開する Web サーバ。
//
//	go run ./web/fileserver -dir ./web/fileserver/public
//
// を実行して http://localhost:8080/ を開くと、public の index.html が表示される。
//
// 公開するディレクトリは -dir で指定する。http.Dir(".") で実行したディレクトリを
// まるごと公開すると、.git などの隠しディレクトリやソースコードまで見えてしまうため。
// 名前が . で始まるファイルやディレクトリには 404 を返す。
//
// ディレクトリは os.DirFS ではなく os.OpenRoot（Go 1.24 以降）で開く。os.DirFS は、
// ディレクトリの中にある、外を指すシンボリックリンクをたどってしまうが、
// os.Root はディレクトリの外に出るアクセスを拒否する。
package main

import (
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
)

// hideDotFiles は、パスに . で始まる要素（.git、.env など）を含むリクエストに 404 を返す。
// それ以外のリクエストは next に渡す。
func hideDotFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for elem := range strings.SplitSeq(r.URL.Path, "/") {
			if strings.HasPrefix(elem, ".") {
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// newHandler は fsys の中身を公開するハンドラを返す。
func newHandler(fsys fs.FS) http.Handler {
	return hideDotFiles(http.FileServerFS(fsys)) // http.FileServerFS は Go 1.22 以降
}

func main() {
	addr := flag.String("addr", "localhost:8080", "待ち受けるアドレス")
	dir := flag.String("dir", "public", "公開するディレクトリ")
	flag.Parse()

	root, err := os.OpenRoot(*dir) // プログラムが終わるまで使うので閉じない
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", newHandler(root.FS()))
	log.Printf("%s を http://%s/ で公開します", *dir, *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
