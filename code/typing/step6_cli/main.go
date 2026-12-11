// step6_cli は、タイピングゲームの完成版。
//
// 問題文を1問ずつ表示し、表示し終えてから制限時間内に、問題文と Enter を
// 正しく入力できれば成功。結果は JSON のファイルに記録し、問題ごとの自己ベストを表示する。
//
// 使い方:
//
//	step6_cli [オプション]
//
// オプション:
//
//	-file ファイル     問題文のファイル。1行に1問。空行と # で始まる行は読み飛ばす。
//	                   指定しなければ、プログラムに埋め込んだ問題文を使う
//	-limit 時間        問題文を表示し終えてからの制限時間（既定値 5s）
//	-interval 時間     問題文を1文字表示する間隔（既定値 200ms）
//	-records ファイル  記録を保存するファイル（既定値はユーザーの設定ディレクトリの下）
//	-log ファイル      動作の記録（ログ）を JSON で書き出すファイル（既定値は書き出さない）
//	-version           バージョンを表示して終わる
//
// 時間は 5s、1m30s、200ms のように書く（time.ParseDuration の形式）。
// -version を指定したときも、ほかのオプションをすべて検査し、誤りがあればエラーにする。
//
// 終了コードは、すべての問題に成功したら 0、成功しなかった問題があれば 1、
// オプションの誤りは 2。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/tntetsu/go-studyroom/code/textbox"
)

// options はコマンドラインのオプション。
type options struct {
	file     string
	limit    time.Duration
	interval time.Duration
	records  string
	logFile  string
	version  bool
}

// parseOptions は args（プログラム名を除いたコマンドライン引数）を読む。
// 誤りや使い方の説明は output に書く。-h が指定されたら flag.ErrHelp を返す。
func parseOptions(args []string, output io.Writer) (options, error) {
	var opts options
	fs := flag.NewFlagSet("step6_cli", flag.ContinueOnError)
	fs.SetOutput(output)
	fs.StringVar(&opts.file, "file", "", "問題文の`ファイル`（1行に1問。指定しなければ埋め込んだ問題文）")
	fs.DurationVar(&opts.limit, "limit", 5*time.Second, "問題文を表示し終えてからの制限`時間`")
	fs.DurationVar(&opts.interval, "interval", 200*time.Millisecond, "問題文を1文字表示する`間隔`")
	fs.StringVar(&opts.records, "records", "", "記録を保存する`ファイル`（指定しなければユーザーの設定ディレクトリの下）")
	fs.StringVar(&opts.logFile, "log", "", "ログを JSON で書き出す`ファイル`（指定しなければ書き出さない）")
	fs.BoolVar(&opts.version, "version", false, "バージョンを表示して終わる")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "使い方: step6_cli [オプション]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return options{}, err // 誤りと使い方は fs が output に書いている
	}
	if fs.NArg() > 0 {
		err := fmt.Errorf("余分な引数があります: %q", fs.Args())
		fmt.Fprintln(output, err)
		fs.Usage()
		return options{}, err
	}
	if opts.limit <= 0 || opts.interval <= 0 {
		err := errors.New("-limit と -interval には正の時間を指定してください")
		fmt.Fprintln(output, err)
		return options{}, err
	}
	return opts, nil
}

// buildVersion は、配布用にビルドするとき、
//
//	go build -ldflags "-X main.buildVersion=v1.0.0"
//
// のようにして設定するバージョン。設定しなければ空。
var buildVersion string

// version は、プログラムのバージョンと、ビルドしたときのコミット、Go のバージョンを返す。
// バージョンは buildVersion、なければ実行ファイルに記録されたモジュールのバージョンを使う。
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "不明"
	}
	v := info.Main.Version
	if buildVersion != "" {
		v = buildVersion
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			v += " (" + s.Value + ")"
		}
	}
	return v + " " + info.GoVersion
}

// newLogger は、path に JSON でログを書く slog.Logger を返す。
// path が空なら、何も書かない Logger を返す。返す関数でファイルを閉じる。
func newLogger(path string) (*slog.Logger, func() error, error) {
	if path == "" {
		return slog.New(slog.DiscardHandler), func() error { return nil }, nil
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return nil, nil, err
	}
	return slog.New(slog.NewJSONHandler(f, nil)), f.Close, nil
}

// playInTerminal は、端末を raw モードにしてゲームを行い、記録を返す。
// 戻る前に端末を元に戻す。
func playInTerminal(ctx context.Context, cfg config, problems []string, logger *slog.Logger) ([]Record, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, errors.New("端末から実行してください（入力をリダイレクトすると raw モードにできません）")
	}
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return nil, fmt.Errorf("raw モードにできません: %w", err)
	}
	scr := textbox.Std()
	defer func() {
		scr.Clear()
		scr.Move(0, 0)
		scr.ShowCursor()
		if err := term.Restore(fd, oldState); err != nil {
			fmt.Fprintln(os.Stderr, "端末の設定を戻せませんでした:", err)
		}
	}()
	scr.HideCursor()

	keys := make(chan keyEvent)
	go readKeys(ctx, os.Stdin, keys) // プログラムの終わりまで動かす
	return session(ctx, keys, newScreen(scr), cfg, problems, logger)
}

// run はプログラム全体を実行し、終了コードを返す。
func run(args []string) int {
	opts, err := parseOptions(args, os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}
	if opts.version {
		fmt.Println(version())
		return 0
	}

	logger, closeLog, err := newLogger(opts.logFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ログのファイルを開けません:", err)
		return 1
	}
	defer closeLog()

	problems, err := loadProblems(opts.file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "問題文を読めません:", err)
		return 1
	}
	path := opts.records
	if path == "" {
		if path, err = defaultRecordsPath(); err != nil {
			fmt.Fprintln(os.Stderr, "記録を保存する場所が分かりません:", err)
			return 1
		}
	}
	// ゲームの前に読んでおく。読めないファイルを、新しい記録だけで上書きしないため
	old, err := loadRecords(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "記録を読めません:", err)
		return 1
	}
	logger.Info("開始", "problems", len(problems), "records", path)

	// 割り込み（kill コマンドなど）や終了のシグナルでも、端末を戻し、記録を保存してから終わる。
	// raw モードの Ctrl-C はシグナルではなく文字として届く。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config{interval: opts.interval, limit: opts.limit, tick: time.Second}
	records, err := playInTerminal(ctx, cfg, problems, logger)
	if err != nil && !errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, err)
		logger.Error("ゲームを続けられません", "err", err)
		if len(records) == 0 {
			return 1
		}
	}

	allSuccess := len(records) == len(problems)
	for _, r := range records {
		fmt.Printf("%s  %s\n", r.Problem, r.Result)
		if r.Result != success {
			allSuccess = false
		} else if b, ok := best(old, r.Problem); !ok || r.Millis < b.Millis {
			fmt.Printf("  %.1f秒 自己ベスト！\n", float64(r.Millis)/1000)
		} else {
			fmt.Printf("  %.1f秒（自己ベストは %.1f秒）\n", float64(r.Millis)/1000, float64(b.Millis)/1000)
		}
	}
	if err := saveRecords(path, append(old, records...)); err != nil {
		fmt.Fprintln(os.Stderr, "記録を保存できません:", err)
		logger.Error("記録を保存できない", "err", err)
		return 1
	}
	logger.Info("終了", "saved", len(records))
	if !allSuccess {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:]))
}
