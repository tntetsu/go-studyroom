// greet は、フォームに名前と言語を入力すると、その言語であいさつする Web サーバ。
//
// 気をつけていること:
//   - html/template を使う。html/template は、埋め込む場所
//     （本文、属性、URL、JavaScript など）に応じて自動的にエスケープする。
//     フォームから来た値をエスケープせずに出力すると、細工した値を送るだけで
//     任意の HTML やスクリプトを埋め込める（XSS）。
//   - フォームからはあいさつ文そのものではなく言語コード（en、ja など）を受け取り、
//     あいさつ文はサーバ側の表から選ぶ。知らない言語コードは 400 Bad Request にする。
//   - テンプレートは起動時に1回だけ読み込む。embed でテンプレートを実行ファイルに
//     埋め込むので、どのディレクトリから実行してもテンプレートが見つかる。
package main

import (
	"embed"
	"flag"
	"html/template"
	"log"
	"net/http"
)

//go:embed hello.html
var templateFS embed.FS

var tmpl = template.Must(template.ParseFS(templateFS, "hello.html"))

// language は選べる言語。
type language struct {
	Code     string // フォームで送る値
	Name     string // 選択肢に表示する名前
	Greeting string // あいさつ（名前の前に付ける）
}

var languages = []language{
	{"en", "English", "Hello, "},
	{"ja", "日本語", "こんにちは，"},
	{"zh", "中文", "你好 "},
	{"ko", "한국어", "안녕하세요？"},
	{"eo", "Esperanto", "Bonan tagon, "},
}

func findLanguage(code string) (language, bool) {
	for _, l := range languages {
		if l.Code == code {
			return l, true
		}
	}
	return language{}, false
}

// page はテンプレートに渡すデータ。
type page struct {
	Languages []language
	Selected  string // 選ばれている言語コード
	Who       string
	Greeting  string
}

func handler(w http.ResponseWriter, r *http.Request) {
	p := page{Languages: languages, Selected: "en", Who: r.FormValue("who")}
	if code := r.FormValue("lang"); code != "" {
		l, ok := findLanguage(code)
		if !ok {
			http.Error(w, "知らない言語です", http.StatusBadRequest)
			return
		}
		p.Selected, p.Greeting = l.Code, l.Greeting
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, p); err != nil {
		log.Println("テンプレートの実行に失敗:", err)
	}
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", handler) // パスが / ちょうどのときだけ。/favicon.ico などは 404 にする
	return mux
}

func main() {
	addr := flag.String("addr", "localhost:8080", "待ち受けるアドレス")
	flag.Parse()

	log.Printf("http://%s/ で待ち受けます", *addr)
	log.Fatal(http.ListenAndServe(*addr, newMux()))
}
