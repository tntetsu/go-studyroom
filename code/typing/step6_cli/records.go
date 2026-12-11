package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Record は1問ごとの結果の記録。
type Record struct {
	Date    time.Time `json:"date"`
	Problem string    `json:"problem"`
	Result  result    `json:"result"` // "success" などの文字列になる（result の MarshalText）
	// Millis は、問題を始めてから正しく入力し終えるまでのミリ秒。成功したときだけ記録する。
	// time.Duration には encoding/json/v2 での決まった表し方がない（そのまま渡すとエラーになる）ので、
	// 単位を名前に入れた整数で保存する。
	Millis int64 `json:"millis,omitzero"`
}

// defaultRecordsPath は、記録を保存する既定のファイルを返す。
// OS ごとに決まった、ユーザーの設定を置くディレクトリの下に置く
// （Linux では ~/.config、macOS では ~/Library/Application Support、Windows では %AppData%）。
func defaultRecordsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "go-studyroom", "typing-records.json"), nil
}

// loadRecords は path から記録を読む。ファイルがなければ、記録なしとして nil を返す。
func loadRecords(path string) ([]Record, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var records []Record
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

// saveRecords は records を path に保存する。ディレクトリがなければ作る。
// 一時ファイルに書いてから名前を変えるので、書き込みの途中で止まっても元のファイルが壊れない。
func saveRecords(path string, records []Record) error {
	data, err := json.Marshal(records, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".typing-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // 名前を変えたあとは、ファイルがないので失敗するだけ
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// best は、records のうち problem に成功した記録で、いちばん速いものを返す。
// 成功した記録がなければ false を返す。
func best(records []Record, problem string) (Record, bool) {
	var b Record
	found := false
	for _, r := range records {
		if r.Problem != problem || r.Result != success {
			continue
		}
		if !found || r.Millis < b.Millis {
			b, found = r, true
		}
	}
	return b, found
}
