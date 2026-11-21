# Go言語の勉強部屋 2026 サンプルコード

Qiita の連載「Go言語の勉強部屋 2026」のサンプルコードです。2012年に研究室のホームページで公開した「Go言語の勉強部屋」を、今の Go に合わせて書き直しました。

- 想定読者: C、C++、Java などでプログラミングの経験がある人（Go の入門であって、プログラミングの入門ではありません）
- 2012年版（原文）: https://sites.google.com/site/tntetsulab/studyroom/go1

## ディレクトリ

| パス | 内容 |
|---|---|
| [code/](code/) | サンプルコード（1つの Go モジュール）。各回のプログラムと、演習の解答例（`code/exercises/`）。2012年版との対応は [code/README.md](code/README.md) |
| [legacy/](legacy/) | 2012年版のページを Markdown にしたものと、2012年版のコード（`legacy/_code/`）。原文のまま残しています |

## 動かし方

Go 1.27 以上が必要です。`code/` ディレクトリで実行します。

```bash
cd code
```

```bash
go run ./basics/hello
```

```bash
go test ./...
```

GitHub Actions で、Linux・macOS・Windows のそれぞれで `go vet`、`go build`、`go test` を実行しています（Linux では gofmt、staticcheck、`go test -race` も）。

## ライセンス

| 対象 | ライセンス |
|---|---|
| 文章（`legacy/*.md`、各 README） | [クリエイティブ・コモンズ 表示 4.0 国際（CC BY 4.0）](https://creativecommons.org/licenses/by/4.0/deed.ja)。全文は [LICENSE-CC-BY-4.0.txt](LICENSE-CC-BY-4.0.txt) |
| プログラムコード（`code/`、`legacy/_code/`） | [MIT License](LICENSE) |

Copyright (c) 2012-2026 Tetsuo Tanaka
