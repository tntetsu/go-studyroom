package jsoncompare_test

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"fmt"
)

type Memo struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

// nil のスライスは、v1 では null、v2 では空の配列 [] になる。
func Example_nilSlice() {
	m := Memo{Title: "買い物"} // Tags は nil
	b1, _ := jsonv1.Marshal(m)
	b2, _ := json.Marshal(m)
	fmt.Println("v1:", string(b1))
	fmt.Println("v2:", string(b2))
	// Output:
	// v1: {"title":"買い物","tags":null}
	// v2: {"title":"買い物","tags":[]}
}

// v1 は、JSON の名前とフィールドの名前を、大文字と小文字を区別せずに対応させる。
// v2 は区別する。
func Example_caseSensitive() {
	data := []byte(`{"TITLE":"大文字"}`)
	var m1, m2 Memo
	err1 := jsonv1.Unmarshal(data, &m1)
	err2 := json.Unmarshal(data, &m2)
	fmt.Printf("v1: %q %v\n", m1.Title, err1)
	fmt.Printf("v2: %q %v\n", m2.Title, err2)
	// Output:
	// v1: "大文字" <nil>
	// v2: "" <nil>
}

// 同じ名前が2回現れる JSON を、v1 は受け付け（後の値が残る）、v2 はエラーにする。
func Example_duplicateNames() {
	data := []byte(`{"title":"本物","title":"偽物"}`)
	var m1, m2 Memo
	err1 := jsonv1.Unmarshal(data, &m1)
	err2 := json.Unmarshal(data, &m2)
	fmt.Printf("v1: %q %v\n", m1.Title, err1)
	fmt.Printf("v2: %v\n", err2)
	// Output:
	// v1: "偽物" <nil>
	// v2: jsontext: duplicate object member name "title"
}

// UTF-8 として正しくないバイトを、v1 は置換文字 U+FFFD に置き換え、v2 はエラーにする。
func Example_invalidUTF8() {
	data := []byte("{\"title\":\"\xff\"}")
	var m1, m2 Memo
	err1 := jsonv1.Unmarshal(data, &m1)
	err2 := json.Unmarshal(data, &m2)
	fmt.Printf("v1: %+q %v\n", m1.Title, err1)
	fmt.Printf("v2: %v\n", err2)
	// Output:
	// v1: "\ufffd" <nil>
	// v2: jsontext: invalid UTF-8 within "/title" after offset 10
}
