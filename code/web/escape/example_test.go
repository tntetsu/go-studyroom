package escape_test

import (
	htmltemplate "html/template"
	"os"
	texttemplate "text/template"
)

// フォームから送られてきた、と考える値。
const input = `<script>alert("XSS")</script>`

// text/template は値をそのまま埋め込む。ブラウザはこのスクリプトを実行してしまう。
func Example_textTemplate() {
	t := texttemplate.Must(texttemplate.New("").Parse("<p>こんにちは，{{.}}さん</p>\n"))
	t.Execute(os.Stdout, input)
	// Output:
	// <p>こんにちは，<script>alert("XSS")</script>さん</p>
}

// html/template は、HTML の特別な文字（< > " ' &）をエスケープする。
func Example_htmlTemplate() {
	t := htmltemplate.Must(htmltemplate.New("").Parse("<p>こんにちは，{{.}}さん</p>\n"))
	t.Execute(os.Stdout, input)
	// Output:
	// <p>こんにちは，&lt;script&gt;alert(&#34;XSS&#34;)&lt;/script&gt;さん</p>
}

// html/template は、同じ値でも、埋め込む場所に合わせてエスケープの仕方を変える。
func Example_contexts() {
	const page = `<a href="/search?q={{.}}" title="{{.}}">{{.}}</a>
<script>const q = {{.}};</script>
`
	t := htmltemplate.Must(htmltemplate.New("").Parse(page))
	t.Execute(os.Stdout, `Tom & "Jerry"`)
	// Output:
	// <a href="/search?q=Tom%20%26%20%22Jerry%22" title="Tom &amp; &#34;Jerry&#34;">Tom &amp; &#34;Jerry&#34;</a>
	// <script>const q = "Tom \u0026 \"Jerry\"";</script>
}

// URL を埋め込む場所に javascript: などの危険なスキームが来ると、
// 値の代わりに #ZgotmplZ を出力する。
func Example_unsafeURL() {
	t := htmltemplate.Must(htmltemplate.New("").Parse(`<a href="{{.}}">リンク</a>` + "\n"))
	t.Execute(os.Stdout, "javascript:alert(1)")
	t.Execute(os.Stdout, "https://go.dev/")
	// Output:
	// <a href="#ZgotmplZ">リンク</a>
	// <a href="https://go.dev/">リンク</a>
}

// template.HTML 型の値は「安全な HTML」とみなされ、エスケープされない。
// 利用者が入力した文字列を template.HTML に変換してはいけない。
func Example_trustedHTML() {
	t := htmltemplate.Must(htmltemplate.New("").Parse("<p>{{.}}</p>\n"))
	t.Execute(os.Stdout, htmltemplate.HTML(input)) // 誤り：エスケープされない
	// Output:
	// <p><script>alert("XSS")</script></p>
}
