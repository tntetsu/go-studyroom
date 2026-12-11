// memo は、タイトルと本文と日時を保存できるメモアプリ。
//
//	go run ./web/memo -file memo.json
//
// を実行して http://localhost:8080/ を開く。Ctrl-C で終了する。
//
// 気をつけていること:
//   - データ競合: net/http はリクエストごとに別のゴルーチンでハンドラを呼ぶので、
//     メモの一覧をハンドラ間でそのまま共有すると、同時にアクセスしたときにデータ競合が起きる。
//     Store 型にまとめ、ミューテックスで守る（store.go）。
//   - XSS: html/template を使い、入力された文字列は必ずエスケープして出力する。
//     本文の改行は <br /> に置き換えず、CSS の white-space: pre-wrap で表示する。
//   - 保存: 追加のたびに JSON ファイルへ保存する（encoding/json/v2）。独自の形式にしないので、
//     タイトルに改行を含めてもファイルが壊れない。
//   - CSRF: ほかのサイトのページから送られた POST を http.CrossOriginProtection で拒否する。
//     データを変える処理は POST だけで受け付け、GET では何も変えない。
//   - 終了: Ctrl-C（シグナル）で、処理中のリクエストを終えてから止まる
//     （http.Server.Shutdown）。URL にアクセスしてサーバを止める仕組みは作らない。
//   - 入力の検査: タイトルが空のメモや、極端に大きいリクエストを受け付けない。
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed memo.html
var templateFS embed.FS

var tmpl = template.Must(template.ParseFS(templateFS, "memo.html"))

const (
	maxTitle   = 100       // タイトルの最大文字数
	maxBody    = 2000      // 本文の最大文字数
	maxRequest = 64 * 1024 // リクエストの本文の最大バイト数
)

// app はメモアプリのハンドラをまとめたもの。
type app struct {
	store *Store
	now   func() time.Time // 現在時刻（テストで差し替える）
}

// routes は、メモアプリのすべてのリクエストを受け付けるハンドラを返す。
func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.list) // {$} は「/ ちょうど」だけに一致する
	mux.HandleFunc("POST /memo", a.add)
	// ほかのサイトから送られた POST などを 403 Forbidden で拒否する（Go 1.25 以降）
	return http.NewCrossOriginProtection().Handler(mux)
}

// listPage は一覧のページのテンプレートに渡すデータ。
// 入力に誤りがあったときは、利用者が書き直せるように、入力された値も渡す。
type listPage struct {
	Memos []Memo
	Error string
	Title string // 入力されたタイトル（誤りがあったとき）
	Body  string // 入力された本文（誤りがあったとき）
}

func (a *app) list(w http.ResponseWriter, _ *http.Request) {
	a.render(w, http.StatusOK, listPage{Memos: a.store.List()})
}

func (a *app) add(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequest)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "リクエストが大きすぎるか、形式が正しくありません", http.StatusBadRequest)
		return
	}
	// テキストエリアの改行はブラウザから \r\n で届くので、\n にそろえる
	title := strings.TrimSpace(r.PostForm.Get("title"))
	body := strings.ReplaceAll(r.PostForm.Get("body"), "\r\n", "\n")

	var msg string
	switch {
	case title == "":
		msg = "タイトルを入力してください"
	case strings.ContainsAny(title, "\r\n"):
		msg = "タイトルに改行は使えません"
	case utf8.RuneCountInString(title) > maxTitle: // 文字数は Unicode のコードポイント（rune）の数で数える
		msg = "タイトルが長すぎます"
	case utf8.RuneCountInString(body) > maxBody:
		msg = "本文が長すぎます"
	}
	if msg != "" {
		a.render(w, http.StatusBadRequest, listPage{Memos: a.store.List(), Error: msg, Title: title, Body: body})
		return
	}

	if err := a.store.Add(Memo{Title: title, Body: body, Date: a.now()}); err != nil {
		log.Println("保存に失敗:", err)
		http.Error(w, "保存に失敗しました", http.StatusInternalServerError)
		return
	}
	// 追加したら一覧へリダイレクトする（POST/Redirect/GET）。
	// こうすると、ブラウザで再読み込みしても同じメモが二重に追加されない。
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) render(w http.ResponseWriter, code int, p listPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := tmpl.Execute(w, p); err != nil {
		log.Println("テンプレートの実行に失敗:", err)
	}
}

// serve は ln で srv を動かす。ctx がキャンセルされたら、新しい接続の受け付けをやめ、
// 処理中のリクエストが終わるのを最大 timeout まで待ってから戻る。
//
// Shutdown を呼ぶと Serve はすぐに http.ErrServerClosed を返すが、その時点では
// 処理中のリクエストはまだ終わっていない。そこで、Shutdown を呼んだゴルーチンから
// 結果を受け取り、Shutdown が終わるまで待ってから戻る。
func serve(ctx context.Context, srv *http.Server, ln net.Listener, timeout time.Duration) error {
	shutdownDone := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		shutdownDone <- srv.Shutdown(shutdownCtx)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-shutdownDone
}

func main() {
	addr := flag.String("addr", "localhost:8080", "待ち受けるアドレス")
	file := flag.String("file", "memo.json", "メモを保存するファイル")
	flag.Parse()

	store, err := OpenStore(*file)
	if err != nil {
		log.Fatal("メモファイルを読めません: ", err)
	}
	a := &app{store: store, now: time.Now}
	srv := &http.Server{Handler: a.routes()}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}

	// Ctrl-C で ctx がキャンセルされたら、処理中のリクエストを終えてから止める。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	log.Printf("http://%s/ で待ち受けます（メモは %s に保存）", *addr, *file)
	if err := serve(ctx, srv, ln, 5*time.Second); err != nil {
		log.Fatal(err)
	}
	log.Println("終了しました")
}
