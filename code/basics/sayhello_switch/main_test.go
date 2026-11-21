package main

import "testing"

func TestSayHello(t *testing.T) {
	tests := []struct {
		lang int
		want string
	}{
		{0, "Hello, World!"},
		{1, "こんにちは、世界。"},
		{2, "Bonan tagon"},
		{3, "何語で言えばいいの？"},
		{100, "何語で言えばいいの？"},
	}
	for _, tt := range tests {
		if got := SayHello(tt.lang); got != tt.want {
			t.Errorf("SayHello(%d) = %q, want %q", tt.lang, got, tt.want)
		}
	}
}
