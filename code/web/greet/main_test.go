package main

import (
	"io"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func post(t *testing.T, form url.Values) (int, string) {
	t.Helper()
	req := httptest.NewRequest("POST", "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler(rec, req)
	body, _ := io.ReadAll(rec.Result().Body)
	return rec.Code, string(body)
}

func TestGreet(t *testing.T) {
	code, body := post(t, url.Values{"who": {"Gopher"}, "lang": {"ja"}})
	if code != 200 || !strings.Contains(body, "<p>こんにちは，Gopher!</p>") {
		t.Errorf("code = %d, body = %s", code, body)
	}
	if !strings.Contains(body, `<option value="ja" selected>`) {
		t.Error("選んだ言語が selected になっていない")
	}
}

func TestEscape(t *testing.T) {
	_, body := post(t, url.Values{"who": {`<script>alert(1)</script>`}, "lang": {"en"}})
	if strings.Contains(body, "<script>") {
		t.Fatalf("名前がエスケープされていない: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Errorf("エスケープされた名前が見つからない: %s", body)
	}
}

// 知らない言語コードは 400 にし、送られた値をページに埋め込まない（XSS を防ぐ）。
func TestUnknownLanguage(t *testing.T) {
	code, body := post(t, url.Values{"who": {"x"}, "lang": {`<script>alert(1)</script>`}})
	if code != 400 || strings.Contains(body, "<script>") {
		t.Errorf("code = %d, body = %s", code, body)
	}
}
