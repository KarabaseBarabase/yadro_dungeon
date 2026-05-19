package timefmt

import (
	"testing"
	"time"
)

func TestParseClock(t *testing.T) {
	tests := []struct {
		in      string
		want    time.Duration
		wantErr bool
	}{
		{"00:00:00", 0, false},
		{"14:05:00", 14*time.Hour + 5*time.Minute, false},
		{"23:59:59", 23*time.Hour + 59*time.Minute + 59*time.Second, false},
		{"24:00:00", 0, true}, // hours out of range
		{"14:60:00", 0, true}, // minutes out of range
		{"1:05:00", 0, true},  // missing leading zero
		{"14-05-00", 0, true}, // wrong separator
		{"14:05", 0, true},    // too few parts
		{"14:05:00:01", 0, true},
		{"", 0, true},
	}
	for _, tc := range tests {
		got, err := ParseClock(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseClock(%q) err=%v wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("ParseClock(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestFormatClock(t *testing.T) {
	tests := []struct {
		in   time.Duration
		want string
	}{
		{0, "00:00:00"},
		{14*time.Hour + 5*time.Minute, "14:05:00"},
		{24 * time.Minute, "00:24:00"},
		{11 * time.Minute, "00:11:00"},
		{-time.Second, "00:00:00"}, // clamped
		{2 * time.Second, "00:00:02"},
	}
	for _, tc := range tests {
		if got := FormatClock(tc.in); got != tc.want {
			t.Errorf("FormatClock(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
