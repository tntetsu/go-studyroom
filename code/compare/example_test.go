package compare_test

import (
	"fmt"
	"strconv"
	"sync"
)

// 型は名前の後ろに書く。:= を使うと、右辺から型を推論して宣言できる。
func Example_declarations() {
	var n int // C++・Java: int n;（Go では必ずゼロ値で初期化される）
	s := "Go" // string 型になる
	a, b := 1, 2
	a, b = b, a // 多重代入で入れ替える
	fmt.Println(n, s, a, b)
	// Output: 0 Go 2 1
}

// 失敗は例外ではなく、最後の戻り値の error で返す。
func Example_errors() {
	n, err := strconv.Atoi("12a")
	if err != nil {
		fmt.Println("エラー:", err)
		return
	}
	fmt.Println(n)
	// Output: エラー: strconv.Atoi: parsing "12a": invalid syntax
}

// 配列は値なので、代入するとコピーされる。
// スライスとマップは中身へのポインタを持つので、代入しても同じ中身を指す。
func Example_values() {
	arr := [3]int{1, 2, 3}
	arr2 := arr
	arr2[0] = 100

	s := []int{1, 2, 3}
	s2 := s
	s2[0] = 100

	m := map[string]int{"a": 1}
	m2 := m
	m2["a"] = 100

	fmt.Println(arr[0], s[0], m["a"])
	// Output: 1 100 100
}

type point struct{ X, Y int }

// 構造体へのポインタでも、フィールドは -> ではなく . で参照する。ポインタ演算はできない。
func Example_pointers() {
	p := &point{X: 1, Y: 2} // C++: new point{1, 2}、Java: new Point(1, 2)（Go では delete は要らない）
	p.X = 10
	q := *p // 構造体の値をコピーする
	q.Y = 20
	fmt.Println(*p, q)
	// Output: {10 2} {10 20}
}

// switch の case は自動で抜ける（break は要らない）。case に複数の値を書ける。
func Example_switch() {
	for _, n := range []int{0, 1, 5} {
		switch n {
		case 0, 1:
			fmt.Println(n, "は0か1")
		default:
			fmt.Println(n, "はそれ以外")
		}
	}
	// Output:
	// 0 は0か1
	// 1 は0か1
	// 5 はそれ以外
}

// defer で登録した関数は、囲んでいる関数から戻る直前に実行される。
func Example_defer() {
	work := func() {
		defer fmt.Println("後始末")
		fmt.Println("処理")
	}
	work()
	// Output:
	// 処理
	// 後始末
}

// celsius は摂氏の温度。
type celsius float64

// String を定義しただけで、fmt.Stringer インターフェースを満たす。
// Java の implements のように、満たすことを宣言する必要はない。
func (c celsius) String() string { return fmt.Sprintf("%.1f℃", float64(c)) }

func Example_interfaces() {
	var s fmt.Stringer = celsius(36.5)
	fmt.Println(s)
	// Output: 36.5℃
}

type base struct{}

func (base) Name() string    { return "base" }
func (b base) Hello() string { return "I am " + b.Name() }

// derived は base を埋め込み、同じ名前の Name メソッドを定義する。
type derived struct{ base }

func (derived) Name() string { return "derived" }

// 埋め込みは継承ではない。base の Hello の中の b.Name() は、
// derived の Name ではなく base の Name を呼ぶ（C++ の仮想関数のようには働かない）。
func Example_embedding() {
	var d derived
	fmt.Println(d.Name())
	fmt.Println(d.Hello())
	// Output:
	// derived
	// I am base
}

// stack は、任意の型 T の値を積むスタック（C++ のテンプレート、Java のジェネリクスに当たる）。
type stack[T any] struct{ items []T }

func (s *stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop は最後に積んだ値を取り出す。空なら ok が false になる。
func (s *stack[T]) Pop() (v T, ok bool) {
	if len(s.items) == 0 {
		return v, false
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func Example_generics() {
	var s stack[string]
	s.Push("C++")
	s.Push("Java")
	v, _ := s.Pop()
	fmt.Println(v)
	// Output: Java
}

// go 文で関数を並行に動かし（ゴルーチン）、チャネルで結果を受け取る。
// 結果が届く順番は毎回同じとは限らないが、合計は必ず5になる。
func Example_goroutines() {
	results := make(chan int)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() { results <- i * i })
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Println(sum)
	// Output: 5
}
