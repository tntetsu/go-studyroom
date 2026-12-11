// Package keycount は、押されたキーの回数を数える。
// 第12回の演習1の解答例。複数のゴルーチンから同時に使えるよう、マップを sync.Mutex で守る。
package keycount

import "sync"

// Counter はキーごとの回数を数える。複数のゴルーチンから同時に使っても安全。
// ゼロ値のまま使える。
type Counter struct {
	mu     sync.Mutex // counts を守る
	counts map[rune]int
}

// Add はキー r の回数を1増やす。
func (c *Counter) Add(r rune) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts == nil {
		c.counts = make(map[rune]int) // nil のマップには書き込めないので、最初に作る
	}
	c.counts[r]++
}

// Count はキー r の回数を返す。
func (c *Counter) Count(r rune) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[r] // nil のマップからの読み出しはゼロ値を返す
}
