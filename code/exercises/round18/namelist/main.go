// namelist は、名前の一覧を html/template で HTML のリストにする。
// 第18回の演習1の解答例。
//
// 名前が1つもなければ「まだ誰もいません」と表示する（{{range}} の {{else}}）。
// 名前は利用者が入力したものと考え、html/template にエスケープさせる。
package main

import (
	"html/template"
	"io"
	"log"
	"os"
)

var listTmpl = template.Must(template.New("list").Parse(`<ul>
{{- range .}}
  <li>{{.}}</li>
{{- else}}
  <li>まだ誰もいません</li>
{{- end}}
</ul>
`))

// renderList は names を HTML のリストにして w に書く。
func renderList(w io.Writer, names []string) error {
	return listTmpl.Execute(w, names)
}

func main() {
	if err := renderList(os.Stdout, []string{"Gopher", "<b>Ferris</b>"}); err != nil {
		log.Fatal(err)
	}
	if err := renderList(os.Stdout, nil); err != nil {
		log.Fatal(err)
	}
}
