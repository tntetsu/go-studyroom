package main

import "testing"

func TestLanguageString(t *testing.T) {
	tests := []struct {
		lang Language
		want string
	}{
		{English, "英語"},
		{Japanese, "日本語"},
		{Esperanto, "エスペラント"},
		{French, "フランス語"},
		{Language(7), "Language(7)"},
	}
	for _, tt := range tests {
		if got := tt.lang.String(); got != tt.want {
			t.Errorf("Language(%d).String() = %q, want %q", int(tt.lang), got, tt.want)
		}
	}
}

func TestSetLanguage(t *testing.T) {
	var m MultilingualHello
	if !m.SetLanguage(Esperanto) || m.hello != "Bonan tagon" {
		t.Errorf("SetLanguage(Esperanto): hello = %q", m.hello)
	}
	if !m.SetLanguage(French) || m.hello != "Bonjour le monde" {
		t.Errorf("SetLanguage(French): hello = %q", m.hello)
	}
	if m.SetLanguage(Language(7)) || m.lang != French {
		t.Errorf("SetLanguage(7) は失敗して lang を変えないはず: lang = %v", m.lang)
	}
}
