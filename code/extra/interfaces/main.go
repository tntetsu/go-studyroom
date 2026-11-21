// interfaces は、インターフェース、型 switch、型アサーション、並べ替えの例。
//
// 題材は架空のプログラミングコンテストの結果で、チーム名と得点はすべて架空のもの。
//
// 書き方の要点:
//   - ゲッターのメソッド名に Get を付けない（GetScore ではなく Score）。
//     Effective Go の「Getters」にある慣習。
//   - 追加のメソッドを持つかどうかを、具体的な型ではなく、
//     小さなインターフェースへの型アサーションで調べる。
//   - sort.Sort に加えて、Go 1.21 で入った slices.SortStableFunc でも並べ替える。
package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
)

// Team は、コンテストに参加したチームが共通に持つメソッドの集まり。
// Go のインターフェースは「実装します」と宣言しなくても、
// メソッドがそろっていれば自動的に満たされる（ダックタイピング）。
type Team interface {
	Hello() string // あいさつ
	Score() int    // 得点
}

// Undergraduate は学部生のチーム。大学名を名乗る University メソッドを持つ。
type Undergraduate struct {
	name       string
	university string
	score      int
}

func (u Undergraduate) Hello() string      { return "こんにちは、" + u.name + "です。" }
func (u Undergraduate) Score() int         { return u.score }
func (u Undergraduate) University() string { return u.university + "の学部生チームです。" }

// Graduate は大学院生のチーム。研究室を名乗る Lab メソッドを持つ。
type Graduate struct {
	name  string
	lab   string
	score int
}

func (g Graduate) Hello() string { return "こんにちは、" + g.name + "です。" }
func (g Graduate) Score() int    { return g.score }
func (g Graduate) Lab() string   { return g.lab + "所属です。" }

// Professional は社会人のチーム。あいさつの仕方が違い、追加のメソッドは持たない。
type Professional struct {
	name  string
	score int
}

func (p Professional) Hello() string {
	return "どうも、社会人チームの" + p.name + "です。"
}
func (p Professional) Score() int { return p.score }

// Ranking はコンテストの結果。sort.Interface（Len、Less、Swap）を実装する。
type Ranking []Team

func (r Ranking) Len() int           { return len(r) }
func (r Ranking) Less(i, j int) bool { return r[i].Score() > r[j].Score() } // 得点の高い順
func (r Ranking) Swap(i, j int)      { r[i], r[j] = r[j], r[i] }            // 組み合わせ代入で入れ替え

// introduce はチームのあいさつと、チームの種類に応じた自己紹介を返す。
func introduce(t Team) string {
	s := t.Hello()
	// 型 switch: t の中身の具体的な型で分岐する。
	switch v := t.(type) {
	case Undergraduate:
		s += v.University()
	case Graduate:
		s += v.Lab()
	}
	return s
}

// labName は、t が Lab メソッドを持っていればその結果を返す。
// 具体的な型ではなく「Lab メソッドを持つか」で判定するので、
// あとで Lab メソッドを持つ別の型を追加しても、この関数は変更不要。
func labName(t Team) (string, bool) {
	l, ok := t.(interface{ Lab() string }) // 型アサーション（, ok 付きなら失敗しても panic しない）
	if !ok {
		return "", false
	}
	return l.Lab(), true
}

// contest は架空のコンテストの結果。
func contest() Ranking {
	return Ranking{
		Undergraduate{"チーム・ゴルーチン", "架空工科大学", 820},
		Graduate{"チャネル研究会", "並行計算研究室", 910},
		Professional{"デファー商会", 760},
		Undergraduate{"インターフェイサーズ", "例題大学", 910},
		Graduate{"スライス同好会", "データ構造研究室", 640},
		Professional{"パニック＆リカバー", 880},
	}
}

func main() {
	r := contest()

	// 方法1: sort.Interface を実装して sort.Sort で並べ替える。
	// sort.Sort は安定ではないので、同点のチームの順序は保証されない。
	sort.Sort(r)

	// 方法2: slices.SortStableFunc に比較関数を渡す（Go 1.21 以降）。
	// 安定な並べ替えなので、同点のチームは元の順序のまま。こちらが今の書き方。
	r = contest()
	slices.SortStableFunc(r, func(a, b Team) int {
		return cmp.Compare(b.Score(), a.Score()) // b と a を逆にして降順
	})

	for i, t := range r {
		fmt.Printf("%d位 %4d点: %s\n", i+1, t.Score(), introduce(t))
	}

	fmt.Println()
	for _, t := range r {
		if lab, ok := labName(t); ok {
			fmt.Println("研究室のチーム:", lab)
		}
	}
}
