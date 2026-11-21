package main

import "testing"

func TestTimeOfDay(t *testing.T) {
	tests := []struct {
		hour int
		want string
	}{
		{0, "おはようございます"},
		{9, "おはようございます"},
		{10, "こんにちは"},
		{17, "こんにちは"},
		{18, "こんばんは"},
		{23, "こんばんは"},
	}
	for _, tt := range tests {
		if got := TimeOfDay(tt.hour); got != tt.want {
			t.Errorf("TimeOfDay(%d) = %q, want %q", tt.hour, got, tt.want)
		}
	}
}
