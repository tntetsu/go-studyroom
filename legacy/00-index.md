# Go言語の勉強部屋

> 出典: https://sites.google.com/site/tntetsulab/studyroom/go1  
> 2012年版「Go言語の勉強部屋」（田中哲雄研究室）をMarkdownへ変換したもの。改訂作業用の素材であり、内容は原文のまま（誤記も含む）。コード中の「n行目」は、各コードブロックの先頭行を1行目として数えた行番号。

2012年4月30日作成

Google Go言語（The Go Programming Language version 1：Go 1）の勉強部屋です．

2011年度に実施した3年生向けセミナーの一部（演習問題とその解説）をFacebook ページ「[Google Goプログラミング言語の勉強部屋](http://www.facebook.com/pages/Google-Go%E3%83%97%E3%83%AD%E3%82%B0%E3%83%A9%E3%83%9F%E3%83%B3%E3%82%B0%E8%A8%80%E8%AA%9E%E3%81%AE%E5%8B%89%E5%BC%B7%E9%83%A8%E5%B1%8B/285589121457874)」として公開していますが，Goの安定版リリース時（2012年3月）に言語仕様などが変更されたので，それに合わせて修正したものをこのページに公開します．（Facebookページの使い勝手が悪いので（'&lt;'や'>'があると修正が面倒なので），今回はこちらに公開）．

想定読者は，C，C++，Javaなどでのプログラミング経験があり， [Goプログラミング言語チュートリアル](http://golang.jp/go_tutorial)や雑誌などの解説記事を読んだことがある方です．Go言語の"入門"ですが，プログラミングの入門ではありません．

## Go言語

Goは，2009年10月末にGoogleが発表した新しいプログラミング言語です．2012年3月に安定版（Go version 1：Go 1）がリリースされました．文法はCやJavaと似ていますが，チャネルによる並列処理や，埋め込みによる継承，ダックタイピングなど，CやJavaとは異なる特徴を持っています．C, C++, Javaの後継となるかは未知数ですが，その考え方を知ることは，他の言語でのプログラム開発にも役立つにちがいありません．

- バージョン
  - このページにあるGo言語のコードは，go1.0.1のコンパイラ，パッケージを利用して試しています．
- Go1のインストールとコンパイル
  - 次のサイトを参照してください．
  - go build foo.go でfoo.goというソースファイルをコンパイルしてfooまたはfoo.exeというロードモジュールを生成します．
- リソース
  - [The Go Programming Language golang.org （英語）](http://golang.org/)
  - [プログラミング言語Goの情報サイト golang.jp （日本語）](http://golang.jp/)

## 目次

### 肩慣らしの演習

- [Hello, World!](https://sites.google.com/site/tntetsulab/studyroom/go1/1-0) (演習1-0)
- [関数の定義，制御文if](https://sites.google.com/site/tntetsulab/studyroom/go1/1-1) (演習1-1)
- [制御文 switch](https://sites.google.com/site/tntetsulab/studyroom/go1/1-2) (演習1-2)
- [変数の宣言，配列，制御文 for](https://sites.google.com/site/tntetsulab/studyroom/go1/1-3) (演習1-3)
- [制御文 for range](https://sites.google.com/site/tntetsulab/studyroom/go1/1-4) (演習1-4)
- [構造体，ポインタ，メソッド](https://sites.google.com/site/tntetsulab/studyroom/go1/2-1) (演習2-1)
- [匿名フィールド（埋め込みフィールド）で継承のようなこと](https://sites.google.com/site/tntetsulab/studyroom/go1/2-2) (演習2-2）
- [const，iota](https://sites.google.com/site/tntetsulab/studyroom/go1/2-3) (演習2-3)

### Go言語でタイピングゲーム

- [パッケージtextboxの仕様，スライス，godoc](https://sites.google.com/site/tntetsulab/studyroom/go1/textbox) (準備)
- [パッケージの利用](https://sites.google.com/site/tntetsulab/studyroom/go1/3) (演習3)
- [匿名フィールドの利用，Sleep関数](https://sites.google.com/site/tntetsulab/studyroom/go1/4) (演習4)
- [ゴルーチン，bufioパッケージ，osパッケージ，かな・漢字の扱い](https://sites.google.com/site/tntetsulab/studyroom/go1/5) (演習5)
- [execパッケージ，defer文](https://sites.google.com/site/tntetsulab/studyroom/go1/6) (演習6)
- [チャネル，select文，break文，ビープ音を鳴らす（時間制限を設ける，音を鳴らしてみる）](https://sites.google.com/site/tntetsulab/studyroom/go1/7) (演習7)

### 補足の演習

- [インターフェース，型switch，型アサーション，組み合せ代入](https://sites.google.com/site/tntetsulab/studyroom/go1/a1) (演習a1)
- [関数型，関数リテラル](https://sites.google.com/site/tntetsulab/studyroom/go1/a2) (演習a2)
- [Go言語でWebアプリケーション（httpパッケージ）](https://sites.google.com/site/tntetsulab/studyroom/go1/a3) ( 演習 a3)
- [Go言語でWebアプリケーション（templateパッケージ）](https://sites.google.com/site/tntetsulab/studyroom/go1/a4) ( 演習 a4)
- [Go言語でWebアプリケーション（メモ・アプリ）](https://sites.google.com/site/tntetsulab/studyroom/go1/a5) ( 演習 a5)

## \[tips\] Windows7のコマンドプロンプトの文字コード

Go言語では文字コードとしてUTF-8を使用します．ですから，Windowsのコマンドプロンプトで日本語を表示するGoのプログラムを実行するには，コマンドプロンプトの文字コード（コードページ）をUTF-8に変更する必要があります．

Windows7のコマンドプロンプトでUTF-8を使うには，まずコマンドプロンプトのフォントをラスターフォントから日本語フォント（MSゴシックなど）に変更し，そのあとコードページを変更します．

1. コマンドプロンプトのフォントを日本語フォントにする．
   - ラスターフォントだと，2.で文字コードを変更したとき文字化けする
2. コマンドプロンプトの文字コードをUTF-8にする．
   - コードページを変更すコマンド chcp を用いる．
     - chcp 65001 でコードページがUTF-8になる．
     - コードページを元（shift-JIS）に戻すには chcp 932
     - コードページを参照するには chcp
   - 一度設定すれば変更が保存され，同じショートカットからコマンドプロンプトを立ち上げれば，再度設定する必要はない．
   - 2.を先にやると，1.で日本語フォントを選択できなくなるので注意．
