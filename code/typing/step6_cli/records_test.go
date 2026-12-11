package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSaveAndLoadRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "records.json") // ない sub ディレクトリも作られる
	got, err := loadRecords(path)
	if err != nil || got != nil {
		t.Fatalf("ファイルがないとき: loadRecords = %v, %v", got, err)
	}

	date := time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)
	records := []Record{
		{Date: date, Problem: "Go", Result: success, Millis: 1234},
		{Date: date, Problem: "Go", Result: timeout},
	}
	if err := saveRecords(path, records); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// 結果は名前で保存され、失敗したときは millis を書かない
	for _, want := range []string{`"result": "success"`, `"millis": 1234`, `"result": "timeout"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("保存したファイルに %s がない:\n%s", want, data)
		}
	}
	if strings.Count(string(data), "millis") != 1 {
		t.Errorf("失敗した記録に millis がある:\n%s", data)
	}

	got, err = loadRecords(path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(got, records, func(a, b Record) bool {
		return a.Date.Equal(b.Date) && a.Problem == b.Problem && a.Result == b.Result && a.Millis == b.Millis
	}) {
		t.Errorf("読み直した記録 = %+v, want %+v", got, records)
	}
}

func TestLoadRecordsBroken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.json")
	for _, data := range []string{`{`, `[{"result":"great"}]`} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := loadRecords(path); err == nil {
			t.Errorf("壊れた記録 %s を読んでもエラーにならない", data)
		}
	}
}

func TestBest(t *testing.T) {
	records := []Record{
		{Problem: "A", Result: success, Millis: 3000},
		{Problem: "A", Result: mistake},
		{Problem: "A", Result: success, Millis: 2000},
		{Problem: "B", Result: success, Millis: 1000},
		{Problem: "C", Result: timeout},
	}
	if b, ok := best(records, "A"); !ok || b.Millis != 2000 {
		t.Errorf("best(A) = %+v, %v", b, ok)
	}
	if _, ok := best(records, "C"); ok {
		t.Error("成功していない問題に自己ベストがある")
	}
}
