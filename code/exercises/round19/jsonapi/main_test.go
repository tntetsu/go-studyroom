package main

import (
	"encoding/json/v2"
	"net/http/httptest"
	"testing"
	"time"
)

func get(t *testing.T, store *Store) (string, []Memo) {
	t.Helper()
	rec := httptest.NewRecorder()
	memosHandler(store)(rec, httptest.NewRequest("GET", "/api/memos", nil))
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	body := rec.Body.String()
	var memos []Memo
	if err := json.Unmarshal([]byte(body), &memos); err != nil {
		t.Fatalf("JSON として読めない: %v\n%s", err, body)
	}
	return body, memos
}

func TestEmpty(t *testing.T) {
	body, memos := get(t, &Store{})
	if body != "[]" || len(memos) != 0 {
		t.Errorf("body = %q, want []", body)
	}
}

func TestMemos(t *testing.T) {
	store := &Store{}
	date := time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)
	store.Add(Memo{Title: "買い物", Body: "牛乳\n卵", Date: date})
	store.Add(Memo{Title: `<"引用">`, Date: date})

	body, memos := get(t, store)
	want := `[{"title":"買い物","body":"牛乳\n卵","date":"2026-11-22T10:00:00Z"},{"title":"<\"引用\">","body":"","date":"2026-11-22T10:00:00Z"}]`
	if body != want {
		t.Errorf("body =\n%s\nwant\n%s", body, want)
	}
	if len(memos) != 2 || memos[1].Title != `<"引用">` || !memos[0].Date.Equal(date) {
		t.Errorf("読み直したメモ = %+v", memos)
	}
}
