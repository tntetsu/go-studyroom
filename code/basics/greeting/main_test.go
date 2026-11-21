package main

import "testing"

func TestGreeting(t *testing.T) {
	tests := []struct {
		lang int
		want string
		ok   bool
	}{
		{0, "Hello, World!", true},
		{1, "こんにちは、世界。", true},
		{2, "Bonan tagon", true},
		{3, "", false},
		{-1, "", false},
	}
	for _, tt := range tests {
		got, ok := Greeting(tt.lang)
		if got != tt.want || ok != tt.ok {
			t.Errorf("Greeting(%d) = %q, %v, want %q, %v", tt.lang, got, ok, tt.want, tt.ok)
		}
	}
}
