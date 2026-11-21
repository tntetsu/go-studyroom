package main

import "testing"

func TestGreeting(t *testing.T) {
	tests := []struct {
		lang int
		want string
		ok   bool
	}{
		{0, "Hello, World!", true},
		{3, "Bonjour le monde", true},
		{4, "", false},
	}
	for _, tt := range tests {
		got, ok := Greeting(tt.lang)
		if got != tt.want || ok != tt.ok {
			t.Errorf("Greeting(%d) = %q, %v, want %q, %v", tt.lang, got, ok, tt.want, tt.ok)
		}
	}
}
