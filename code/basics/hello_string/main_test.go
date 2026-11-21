package main

import "testing"

func TestSetHello(t *testing.T) {
	var h HelloWorld
	h.SetHello("Bonan tagon")
	if h != "Bonan tagon" {
		t.Errorf("h = %q, want %q", h, "Bonan tagon")
	}
}
