package reverse

import (
	"testing"
	"unicode/utf8"
)

func TestReverse(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"Go", "oG"},
		{"Go言語", "語言oG"},
	}
	for _, tt := range tests {
		if got := Reverse(tt.in); got != tt.want {
			t.Errorf("Reverse(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// FuzzReverse は、UTF-8 として正しい文字列なら、逆順にしても正しい UTF-8 のままで、
// 2回逆順にすると元に戻ることを確かめる。
func FuzzReverse(f *testing.F) {
	for _, s := range []string{"", "Go", "Go言語"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip("UTF-8 として正しくない入力は対象外")
		}
		r := Reverse(s)
		if !utf8.ValidString(r) {
			t.Errorf("Reverse(%q) = %q は UTF-8 として正しくない", s, r)
		}
		if rr := Reverse(r); rr != s {
			t.Errorf("Reverse(Reverse(%q)) = %q", s, rr)
		}
	})
}
