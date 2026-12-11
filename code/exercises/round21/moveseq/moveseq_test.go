package moveseq

import (
	"math"
	"testing"
)

func TestAppend(t *testing.T) {
	if got, want := Append(3, 8), "\x1b[9;4H"; got != want {
		t.Errorf("Append(3, 8) = %q, want %q", got, want)
	}
}

// FuzzAppend は、どんな座標でも Append と Sprintf が同じ文字列を作ることを確かめる。
// 正しいと分かっている実装と比べるので、期待する値を自分で計算しなくてよい。
func FuzzAppend(f *testing.F) {
	f.Add(0, 0)
	f.Add(79, 23)
	f.Add(-1, -2)
	f.Add(math.MaxInt, math.MinInt) // +1 で int があふれる値
	f.Fuzz(func(t *testing.T, x, y int) {
		if got, want := Append(x, y), Sprintf(x, y); got != want {
			t.Errorf("Append(%d, %d) = %q, want %q", x, y, got, want)
		}
	})
}

func BenchmarkSprintf(b *testing.B) {
	for b.Loop() {
		Sprintf(3, 8)
	}
}

func BenchmarkAppend(b *testing.B) {
	for b.Loop() {
		Append(3, 8)
	}
}
