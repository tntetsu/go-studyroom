package main

import "testing"

func TestHelloWorld(t *testing.T) {
	var h HelloWorld
	if got := h.Hello(); got != "" {
		t.Errorf("ゼロ値の Hello() = %q, want \"\"", got)
	}
	h.SetHello("Bonan tagon")
	if got := h.Hello(); got != "Bonan tagon" {
		t.Errorf("Hello() = %q, want %q", got, "Bonan tagon")
	}
}
