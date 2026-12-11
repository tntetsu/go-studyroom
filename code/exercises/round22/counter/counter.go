// Package counter は、複数のゴルーチンから同時に使えるカウンタを提供する。
// 第22回の演習1の解答例。
//
// 書き直す前のコードとの違い:
//   - インターフェース ICounter と、それを返すコンストラクタをやめ、具体的な型 Counter を公開する。
//     インターフェースは、使う側が必要になったときに、使う側のパッケージで定義すればよい。
//   - sync.Mutex をポインタにせず、値として持つ。こうすると Counter のゼロ値をそのまま使え、
//     コンストラクタがいらない。
//   - ゲッターの名前に Get を付けない（GetCount ではなく Count）。
//   - レシーバの名前は this ではなく、型の名前の頭文字（c）にする。
package counter

import "sync"

// Counter は、複数のゴルーチンから同時に数えられるカウンタ。ゼロ値は0から数えるカウンタとして使える。
// 使い始めたあとでコピーしてはいけない（sync.Mutex を含むため）。
type Counter struct {
	mu sync.Mutex
	n  int
}

// Inc はカウンタを1増やす。
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// Count は今の値を返す。
func (c *Counter) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
