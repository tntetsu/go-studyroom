// Package escape は、text/template と html/template の出力を比べる例を集めたもの。
//
// コードは example_test.go にあり、go test で出力を確かめる。
// html/template は、値を埋め込む場所（本文、属性、URL、JavaScript）に応じて
// エスケープの仕方を変える。text/template は何もエスケープしないので、
// HTML を作るのには使わない。
package escape
