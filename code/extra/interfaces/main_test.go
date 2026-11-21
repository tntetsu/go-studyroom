package main

import (
	"slices"
	"sort"
	"testing"
)

// どの型も Team インターフェースを満たすことを、コンパイル時に確かめる。
var (
	_ Team = Undergraduate{}
	_ Team = Graduate{}
	_ Team = Professional{}
)

func TestSortSort(t *testing.T) {
	r := contest()
	sort.Sort(r)
	if !sort.IsSorted(r) {
		t.Fatal("得点の高い順に並んでいない")
	}
}

func TestSortStableFunc(t *testing.T) {
	r := contest()
	slices.SortStableFunc(r, func(a, b Team) int { return b.Score() - a.Score() })
	var got []string
	for _, team := range r {
		got = append(got, team.Hello())
	}
	want := []string{
		"こんにちは、チャネル研究会です。",    // 910点（元の順序で先）
		"こんにちは、インターフェイサーズです。", // 910点
		"どうも、社会人チームのパニック＆リカバーです。",
		"こんにちは、チーム・ゴルーチンです。",
		"どうも、社会人チームのデファー商会です。",
		"こんにちは、スライス同好会です。",
	}
	if !slices.Equal(got, want) {
		t.Errorf("並び順 = %q, want %q", got, want)
	}
}

func TestIntroduce(t *testing.T) {
	tests := []struct {
		team Team
		want string
	}{
		{Undergraduate{"A", "B大学", 1}, "こんにちは、Aです。B大学の学部生チームです。"},
		{Graduate{"C", "D研究室", 1}, "こんにちは、Cです。D研究室所属です。"},
		{Professional{"E", 1}, "どうも、社会人チームのEです。"},
	}
	for _, tt := range tests {
		if got := introduce(tt.team); got != tt.want {
			t.Errorf("introduce(%#v) = %q, want %q", tt.team, got, tt.want)
		}
	}
}

func TestLabName(t *testing.T) {
	if lab, ok := labName(Graduate{"C", "D研究室", 1}); !ok || lab != "D研究室所属です。" {
		t.Errorf("labName(Graduate) = %q, %v", lab, ok)
	}
	if _, ok := labName(Professional{"E", 1}); ok {
		t.Error("labName(Professional) が ok になった")
	}
}
