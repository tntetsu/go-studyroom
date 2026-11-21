// multilingual は、言語番号を切り替えながら、言語番号とその言語のあいさつを表示する。
//
// あいさつを保持する型 HelloWorld を、言語番号を持つ型 MultilingualHello に埋め込む。
package main

import "fmt"

// HelloWorld はあいさつの文字列を保持する。
type HelloWorld struct {
	hello string
}

// SetHello はあいさつの文字列を設定する。
func (h *HelloWorld) SetHello(hello string) { h.hello = hello }

// Hello はあいさつの文字列を返す。
func (h *HelloWorld) Hello() string { return h.hello }

// SayHello はあいさつを表示する。
func (h *HelloWorld) SayHello() { fmt.Println(h.hello) }

// MultilingualHello は HelloWorld を埋め込み、言語番号 lang を加えた型。
// 埋め込んだ HelloWorld のフィールドとメソッドは、MultilingualHello のものとして使える。
// ただしこれは「継承」ではない。MultilingualHello を HelloWorld として
// 扱える（代入できる）わけではない点に注意（それはインターフェースの役目）。
type MultilingualHello struct {
	HelloWorld // 型名だけを書くと埋め込みになる
	lang       int
}

// SetLanguage は言語番号を設定し、その言語のあいさつにする。
// 知らない言語番号のときは false を返し、何も変えない
// （lang だけ書き換えると、番号とあいさつが食い違ってしまう）。
func (m *MultilingualHello) SetLanguage(lang int) bool {
	var hello string
	switch lang {
	case 0:
		hello = "Hello, World!"
	case 1:
		hello = "こんにちは、世界。"
	case 2:
		hello = "Bonan tagon"
	default:
		return false
	}
	m.lang = lang
	m.hello = hello // 埋め込んだ HelloWorld のフィールドを直接参照できる
	return true
}

// SayHello は言語番号を付けてあいさつを表示する。
// 埋め込んだ HelloWorld にも同じ名前のメソッドがあるが、m.SayHello() と書くと
// 外側の MultilingualHello のメソッドが呼ばれる。
func (m *MultilingualHello) SayHello() { fmt.Printf("%d: %s\n", m.lang, m.hello) }

func main() {
	m := new(MultilingualHello)
	m.SetHello("Hello, World!") // HelloWorld のメソッドをそのまま使える
	m.SayHello()                // MultilingualHello の SayHello が呼ばれる

	m.SetLanguage(1) // もちろん新たに定義したメソッドも使える
	m.SayHello()
	m.SetLanguage(2)
	m.SayHello()

	if !m.SetLanguage(99) {
		fmt.Println("99番の言語は知りません")
	}

	m.HelloWorld.SayHello() // 埋め込んだ HelloWorld の SayHello を呼ぶ
}
