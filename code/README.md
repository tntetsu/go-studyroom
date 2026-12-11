# 改訂版のサンプルコード

2012年版「Go言語の勉強部屋」の演習を、今のGoに合わせて書き直したサンプルコードです。1つの Go モジュールになっています。

- モジュール名: `github.com/tntetsu/go-studyroom/code`
- Go のバージョン: 1.27 以上（`go.mod` の `go 1.27.0`）。それより古い Go でも、`GOTOOLCHAIN` が既定値（`auto`）なら必要な版が自動でダウンロードされます。
- 依存パッケージ: `golang.org/x/term`（端末の raw モード）、`golang.org/x/text`（文字幅の判定）

## 動かし方

`code/` ディレクトリで実行します。

```bash
cd code
```

```bash
go run ./basics/hello
```

```bash
go run ./typing/step5_timelimit
```

すべてのテストを実行するには次のようにします。`-race` を付けるとデータ競合を検出します。

```bash
go test -race ./...
```

Web の演習はブラウザで http://localhost:8080/ を開いて確かめます。`fileserver` と `routing` は公開するディレクトリを `-dir` で指定します。

```bash
go run ./web/fileserver -dir ./web/fileserver/public
```

## 2012年版との対応

| 2012年版 | 改訂版 | 主な内容 |
|---|---|---|
| 演習1-0 | [basics/hello](basics/hello) | Hello, World! |
| 演習1-1 | [basics/sayhello_if](basics/sayhello_if) | 関数、if |
| 演習1-2 | [basics/sayhello_switch](basics/sayhello_switch) | switch |
| （新規） | [basics/greeting](basics/greeting) | 複数の戻り値、初期化文付きの if（第1回で追加） |
| （新規） | [basics/timeofday](basics/timeofday) | 式を省いた switch（第1回で追加） |
| 演習1-3 | [basics/sum_for](basics/sum_for) | 配列とスライス、for |
| 演習1-4 | [basics/sum_range](basics/sum_range) | range |
| （新規） | [basics/collatz](basics/collatz) | 条件だけの for、無限ループと break（第2回で追加） |
| （新規） | [basics/slice_append](basics/slice_append) | append、len と cap、整数の range（Go 1.22）、配列の共有（第2回で追加） |
| （新規） | [basics/minmax](basics/minmax) | 組み込み関数 min・max（Go 1.21）（第2回で追加） |
| （新規） | [basics/wordcount](basics/wordcount) | マップ、strings パッケージ（第3回で追加） |
| （新規） | [basics/stringbytes](basics/stringbytes) | 文字列とバイトと rune（第3回で追加） |
| （新規） | [basics/charcount](basics/charcount) | rune をキーにしたマップ（第3回で追加） |
| （新規） | [basics/config](basics/config) | error、独自のエラー型、%w、errors.Is・AsType・Join、defer（第5回で追加） |
| （新規） | [basics/deferpanic](basics/deferpanic) | defer の実行順、panic と recover（第5回で追加） |
| （新規） | [exercises](exercises) | 第1〜5回、第7〜22回の演習の解答例。テスト付き |
| （新規） | [compare](compare) | C++・Java の経験者向けの早見表（番外編）のコード例。Example テストで出力を確かめる |
| 演習2-1 (1) | [basics/hello_struct](basics/hello_struct) | 構造体、ポインタ、メソッド |
| 演習2-1 (2) | [basics/hello_string](basics/hello_string) | string をもとにした型とメソッド |
| 演習2-2 | [basics/multilingual](basics/multilingual) | 埋め込み |
| 演習2-3 | [basics/language_const](basics/language_const) | 型付きの定数、iota、String メソッド |
| textbox | [textbox](textbox) | 端末の矩形領域に表示するパッケージ。ベンチマーク（B.Loop）とファズテストは第21回で追加 |
| 演習3 | [typing/step1_show](typing/step1_show) | パッケージの利用、モジュール |
| 演習4 | [typing/step2_play](typing/step2_play) | 埋め込みの利用、time.Duration |
| 演習5 | [typing/step3_goroutine](typing/step3_goroutine) | ゴルーチン、bufio、かな・漢字 |
| 演習6 | [typing/step4_rawmode](typing/step4_rawmode) | 端末の raw モード、defer |
| 演習7 | [typing/step5_timelimit](typing/step5_timelimit) | チャネル、select、context、制限時間 |
| （新規） | [typing/step6_cli](typing/step6_cli) | タイピングゲームの完成版。flag、問題文のファイル、記録の JSON（encoding/json/v2）、log/slog、os/signal、バージョンの埋め込み（第20回で追加） |
| （新規） | [pitfalls/leak](pitfalls/leak) | ゴルーチンリークを起こし、goroutineleak プロファイル（Go 1.27）と testing/synctest で見つける。直した版も（第12回で追加） |
| （新規） | [pitfalls/race](pitfalls/race) | データ競合を起こし、-race で見つけ、sync.Mutex で直す。データ競合を起こすテストは `SHOW_RACE=1` のときだけ実行する（第12回で追加） |
| 演習a1 | [extra/interfaces](extra/interfaces) | インターフェース、型 switch、並べ替え |
| （新規） | [extra/writer](extra/writer) | io.Writer と fmt.Stringer を自分で実装し、io.Copy・io.MultiWriter と組み合わせる（第13回で追加） |
| 演習a2 | [extra/funcs](extra/funcs) | 関数型、関数リテラル、クロージャ |
| （新規） | [extra/closures](extra/closures) | クロージャが変数そのものを捕まえること、Go 1.22 のループ変数（第14回で追加） |
| （新規） | [generics/containers](generics/containers) | 型パラメータ、制約、型推論、Go 1.27 のジェネリックメソッド、any との比較（第15回で追加） |
| （新規） | [iterators/containers](iterators/containers) | iter.Seq を返すメソッド、終わりのないイテレータ、slices・maps（第16回で追加） |
| 演習a3 (1) | [web/hello](web/hello) | net/http |
| 演習a3 (2) | [web/fileserver](web/fileserver) | ファイルの公開 |
| 演習a3 (3) | [web/routing](web/routing) | ルーティング（Go 1.22 のパターン） |
| 演習a4 | [web/greet](web/greet) | html/template、フォーム |
| （新規） | [web/escape](web/escape) | text/template と html/template の出力の違い、文脈に応じたエスケープ、#ZgotmplZ。Example テストで出力を確かめる（第18回で追加） |
| 演習a5 | [web/memo](web/memo) | メモアプリ |
| （新規） | [web/jsoncompare](web/jsoncompare) | encoding/json（v1）と encoding/json/v2 の違い。Example テストで出力を確かめる（第19回で追加） |

## 2012年版から直したこと

検証には Go 1.27.0 を使いました（2026年11月）。「確認済み」は、2012年版のコードを実際に動かして問題を再現したものです。

### 並行処理

| 演習 | 2012年版の問題 | 改訂版での対応 |
|---|---|---|
| 演習7 | 結果をバッファなしの `chan bool` で送っていた。main が最初の結果で終わると、残りのゴルーチンは送信したまま永久に止まる（ゴルーチンリーク）。**確認済み**：同じ形のコードを `testing/synctest` で動かすと「blocked goroutines remain」で失敗する | 表示の終わりはチャネルの `close` で知らせる。送信するときは `select` で `ctx.Done()` も待つ。`context` で終わりを伝え、`sync.WaitGroup` で終了を待つ。テストは `synctest` で、ゴルーチンが残らないことも確かめる |
| 演習7 | ゴルーチンを止める手段がなかった | `context.Context` のキャンセルで止める |
| 演習5〜7 | 複数のゴルーチンが同じ端末に書いていた。1回の `Printf` がたまたま1回の書き込みになることに頼っていた（`go test -race` ではデータ競合は報告されなかった） | `textbox.Screen` がミューテックスで出力とカーソル位置を守る |
| 演習a5 | メモのスライスと変数 `err` をハンドラ間で共有していた。net/http はリクエストごとに別のゴルーチンでハンドラを呼ぶ。**確認済み**：`-race` 付きでビルドして同時に40リクエストを送ると、データ競合が5件報告された | `Store` 型にまとめ、`sync.RWMutex` で守る。同時に100リクエストを送るテストを `-race` 付きで実行する |

### 不具合

| 演習 | 2012年版の問題 | 改訂版での対応 |
|---|---|---|
| 演習3 | 文字列の閉じ引用符が全角 `”` で、コンパイルできない | 直した |
| 演習3〜7、a2 | `import "./textbox"` の相対 import が、今のモジュールの仕組みでは使えない | モジュール名からの import にした |
| 演習5 | `ReadByte` のエラーを無視していたので、パイプやファイルからの入力が終わると無限ループした（端末で Ctrl-D を押した場合は、次の読み取りで入力を待つので無限ループにはならない）。**確認済み**：3秒で約7MBの出力 | エラーを調べて終了する |
| 演習6・7 | `stty sane erase ^H` で端末を戻していたため、Backspace が `^?` を送る端末では、終了後に Backspace が効かなくなる。Ctrl-C で中断すると端末がエコーなしのまま残る | `golang.org/x/term` の `MakeRaw` が返す元の状態を `Restore` に渡して戻す（戻せなかったときは標準エラー出力で知らせる）。raw モードでは Ctrl-C を文字として受け取り、端末を戻してから終わる |
| 演習2-2 | 知らない言語番号を指定すると、番号だけ変わってあいさつは前のままになった | 知らない番号では何も変えず、false を返す |
| 演習a5 | `package main` が2行あり、コンパイルできない | 直した |
| 演習a2 | Enter キーの入力のエラーを無視していたので、入力が終わっても先へ進んだ | エラーを調べて終了する |
| 演習a3 (1) | 解説ではポートを「123456」としていたが、ポート番号は0〜65535なので使えない（コードでは 12345 と 10080 が混在） | 既定値を `localhost:8080` にし、`-addr` で変えられるようにした |
| 演習a5 | タイトルに改行を含めると、独自形式の保存ファイルが壊れた。5件ごとに保存していたので、`/quit` 以外で終了すると最大4件が失われた | 追加のたびに JSON ファイルへ保存する。一時ファイルに書いてから名前を変えるので、書き込み途中で止まってもファイルが壊れない |

### セキュリティ

| 演習 | 2012年版の問題 | 改訂版での対応 |
|---|---|---|
| 演習a4 | あいさつ文 `{{.Hello}}` をエスケープせずに出力していた。その値はフォームから送られるので、XSS になる | `html/template` にする。言語はコードで受け取り、あいさつ文はサーバ側の表から選ぶ |
| 演習a5 | 本文の改行を `<br />` に置き換え、`text/template` でエスケープせずに出力していた（XSS） | `html/template` にし、改行は CSS の `white-space: pre-wrap` で表示する |
| 演習a5 | `GET /quit` で誰でもサーバを止められた | 廃止。Ctrl-C で、処理中のリクエストを終えてから止まる |
| 演習a5 | ほかのサイトのページから、メモを追加するフォームを勝手に送らせることができた（CSRF。2012年版を動かして確かめてはいない） | `http.CrossOriginProtection`（Go 1.25）で、ほかのサイトから送られた POST を 403 にする |
| 演習a3 | `http.Dir(".")` で実行ディレクトリをまるごと公開していた（`.git` なども見える） | 公開するディレクトリを指定し、`.` で始まるファイルには 404 を返す。演習a3 (3) の `/fixed/` も `public` ディレクトリだけを公開する。ディレクトリは `os.OpenRoot`（Go 1.24）で開き、外を指すシンボリックリンクをたどらない |
| 演習a3 (1) | URL のパスを `fmt.Fprintf` でそのまま書き出していたので、HTML として解釈されうる | Content-Type を `text/plain` にした |
| 演習a3〜a5 | `:12345` や `:10080`（すべてのネットワークインターフェース）で待ち受けていた | 既定値を `localhost:8080` にし、`-addr` で変えられるようにした |

### 書き方を今のものにした点

- `fmt.Printf(文字列の変数)` を `fmt.Println` にした（`go vet` が警告するため）。
- どの分岐も `return` で終わる `if ... else if` の連続（演習1-1）を、`else` を書かずに if を並べる形にした（Effective Go の慣習）。
- `time.Sleep(5e8)` を `time.Sleep(500 * time.Millisecond)`、または `time.Ticker` にした。
- `GetNumOfVote` のような Get 付きのゲッターをやめた（Go の慣習）。
- 安定でない `sort.Sort` を、同点の要素の順序が変わらない `sort.Stable` にした（演習a1）。新しく書くコードで使う `slices.SortStableFunc`（Go 1.21）が同じ順に並べることも、テストで確かめる。
- ルーティングに Go 1.22 のパターン（`"GET /J"`、`"/hello/{name}"`）を使った。
- `http.HandleFunc`（全体で共有される `DefaultServeMux`）ではなく、`http.NewServeMux` を使った（演習a3 (1)〜(3)、a4、a5 のすべて）。
- テンプレートは `embed` で実行ファイルに埋め込み、起動時に1回だけ読み込むようにした。
- 文字幅の判定を「ASCII 以外はすべて2カラム」から `golang.org/x/text/width` にした。
- 浮動小数点で計算して切り捨てていた式（演習a2）を、整数だけで計算するようにした。
- 配列 `[5]int` をそのまま関数に渡していた（演習1-3）のを、長さを問わず受け取れるスライス `[]int` にした。
- `const English = 0` のように個別に定義していた定数（演習2-3）を、専用の型 `Language` と `iota` で定義し、`String` メソッドを付けた。
- 型名の綴り `MultilingalHello`（演習2-2）を `MultilingualHello` に直した。
- 同じ変数を参照するクロージャで、変数を書き換えながら `y = x/2` と `y = x/4` を描いていた（演習a2）のを、「引数から関数を作る関数」で別々の関数を作るようにした。
- 曲線を textbox で端末に直接描いていた（演習a2）のを、文字の2次元配列（`Canvas`）に描くようにした。端末がなくても描画結果をテストできる。
- 追加のメソッドを持つかを、具体的な型ではなく小さなインターフェースへの型アサーションで調べる方法も示した（演習a1）。
- リダイレクトを 301（恒久的な移動）から 302（一時的な移動）にした（演習a3 (3)）。301 はブラウザに記憶されるので、練習中に行き先を変えると反映されなくなる。
- メモアプリ（演習a5）で、タイトルが空のメモや極端に大きいリクエストを受け付けないようにした。
- メモアプリ（演習a5）の保存を、Go 1.27 の `encoding/json/v2` にした（`encoding/json` のドキュメントが、新しいコードには v2 を勧めているため）。
- あいさつのサーバ（演習a4）のパターンを `/{$}` にし、`/favicon.ico` などのほかのパスは 404 にした。
- textbox の出力先を `io.Writer` にしてテストできるようにし、`Puts` が領域の右端で折り返すようにした。2012年版の textbox の説明にあった「Windows のコマンドプロンプトでは使えない」という制限は、VT100 のエスケープシーケンスに対応した今の端末（Windows Terminal など）では当てはまらない可能性がある（Windows では確認していない）。

### 題材の変更

- 演習a1：「AKB48 第3回選抜総選挙（2011年）の結果」を、架空のプログラミングコンテストの結果に差し替えた。
- 問題文の「Go言語は、Googleが開発した新しいプログラミング言語です。」から「新しい」を外した。
