// language は、日本語、英語、エスペラント、フランス語の順に、言語の名前とその言語のあいさつを表示する。
// 第4回の演習1の解答例で、記事の language_const にフランス語（French）を加えたもの。
package main

import "fmt"

// Language は言語を表す型。int をもとにしているが、ただの int とは区別される。
type Language int

// iota は const ブロックの中で 0, 1, 2, ... と1ずつ増える。
const (
	English   Language = iota // 0
	Japanese                  // 1（型と式は前の行と同じものが繰り返される）
	Esperanto                 // 2
	French                    // 3（行を足すだけで、続きの値になる）
)

// String は言語の名前を返す。String() string メソッドをもつ型は、
// fmt.Println などで表示するときにこのメソッドの結果が使われる（fmt.Stringer）。
func (l Language) String() string {
	switch l {
	case English:
		return "英語"
	case Japanese:
		return "日本語"
	case Esperanto:
		return "エスペラント"
	case French:
		return "フランス語"
	default:
		return fmt.Sprintf("Language(%d)", int(l))
	}
}

// Greeting はその言語のあいさつを返す。
func (l Language) Greeting() (string, bool) {
	switch l {
	case English:
		return "Hello, World!", true
	case Japanese:
		return "こんにちは、世界。", true
	case Esperanto:
		return "Bonan tagon", true
	case French:
		return "Bonjour le monde", true
	default:
		return "", false
	}
}

// HelloWorld はあいさつの文字列を保持する。
type HelloWorld struct {
	hello string
}

// SayHello はあいさつを表示する。
func (h *HelloWorld) SayHello() { fmt.Println(h.hello) }

// MultilingualHello は HelloWorld を埋め込み、言語を加えた型。
type MultilingualHello struct {
	HelloWorld
	lang Language
}

// SetLanguage は言語を設定する。知らない言語なら false を返し、何も変えない。
func (m *MultilingualHello) SetLanguage(lang Language) bool {
	hello, ok := lang.Greeting()
	if !ok {
		return false
	}
	m.lang = lang
	m.hello = hello
	return true
}

func main() {
	var m MultilingualHello
	for _, lang := range []Language{Japanese, English, Esperanto, French} {
		m.SetLanguage(lang)
		fmt.Print(m.lang, ": ") // m.lang.String() が使われる
		m.SayHello()
	}
	fmt.Println(Language(7)) // Language(7)
}
