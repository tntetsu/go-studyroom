package main

import "testing"

func TestSetLanguage(t *testing.T) {
	var m MultilingualHello
	tests := []struct {
		lang      int
		ok        bool
		wantHello string
	}{
		{1, true, "こんにちは、世界。"},
		{0, true, "Hello, World!"},
		{99, false, "Hello, World!"}, // 知らない番号では変わらない
		{2, true, "Bonan tagon"},
	}
	for _, tt := range tests {
		if ok := m.SetLanguage(tt.lang); ok != tt.ok {
			t.Errorf("SetLanguage(%d) = %v, want %v", tt.lang, ok, tt.ok)
		}
		if got := m.Hello(); got != tt.wantHello {
			t.Errorf("SetLanguage(%d) のあと Hello() = %q, want %q", tt.lang, got, tt.wantHello)
		}
	}
}
