package main

import (
	"strings"
	"testing"
)

func TestRenderList(t *testing.T) {
	tests := []struct {
		names []string
		want  string
	}{
		{[]string{"Gopher", "Duke"}, "<ul>\n  <li>Gopher</li>\n  <li>Duke</li>\n</ul>\n"},
		{nil, "<ul>\n  <li>まだ誰もいません</li>\n</ul>\n"},
		{[]string{`<script>alert(1)</script>`}, "<ul>\n  <li>&lt;script&gt;alert(1)&lt;/script&gt;</li>\n</ul>\n"},
	}
	for _, tt := range tests {
		var b strings.Builder
		if err := renderList(&b, tt.names); err != nil {
			t.Fatal(err)
		}
		if got := b.String(); got != tt.want {
			t.Errorf("renderList(%q) =\n%s\nwant\n%s", tt.names, got, tt.want)
		}
	}
}
