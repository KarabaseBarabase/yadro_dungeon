package config

import (
	"strings"
	"testing"
	"time"
)

func TestParseOK(t *testing.T) {
	in := `{"Floors": 2, "Monsters": 2, "OpenAt": "14:05:00", "Duration": 2}`
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if got.Floors != 2 || got.Monsters != 2 {
		t.Errorf("Floors/Monsters wrong: %+v", got)
	}
	if got.OpenAt != 14*time.Hour+5*time.Minute {
		t.Errorf("OpenAt wrong: %v", got.OpenAt)
	}
	if got.CloseAt != 16*time.Hour+5*time.Minute {
		t.Errorf("CloseAt wrong: %v", got.CloseAt)
	}
}

func TestParseValidation(t *testing.T) {
	bad := []string{
		`{"Floors": 1, "Monsters": 2, "OpenAt": "14:05:00", "Duration": 2}`, // need boss + at least 1 monster floor
		`{"Floors": 2, "Monsters": 0, "OpenAt": "14:05:00", "Duration": 2}`,
		`{"Floors": 2, "Monsters": 2, "OpenAt": "14:05:00", "Duration": 0}`,
		`{"Floors": 2, "Monsters": 2, "OpenAt": "bad", "Duration": 2}`,
		`{"Floors": 2, "Monsters": 2, "OpenAt": "14:05:00", "Duration": 2, "Extra": 1}`, // unknown field
	}
	for i, in := range bad {
		if _, err := Parse(strings.NewReader(in)); err == nil {
			t.Errorf("case %d: expected error, got nil", i)
		}
	}
}

// Upper bounds protect against accidental memory blowups from typos.
// We exercise each boundary just above the documented limit.
func TestParseUpperBounds(t *testing.T) {
	bad := []string{
		`{"Floors": 1001, "Monsters": 2, "OpenAt": "14:05:00", "Duration": 2}`,
		`{"Floors": 2, "Monsters": 1001, "OpenAt": "14:05:00", "Duration": 2}`,
		`{"Floors": 2, "Monsters": 2, "OpenAt": "14:05:00", "Duration": 25}`,
	}
	for i, in := range bad {
		if _, err := Parse(strings.NewReader(in)); err == nil {
			t.Errorf("case %d: expected error for out-of-range value, got nil", i)
		}
	}

	// At-the-limit values must still pass — boundaries are inclusive.
	good := []string{
		`{"Floors": 1000, "Monsters": 1000, "OpenAt": "14:05:00", "Duration": 24}`,
	}
	for i, in := range good {
		if _, err := Parse(strings.NewReader(in)); err != nil {
			t.Errorf("case %d: unexpected error at limit: %v", i, err)
		}
	}
}
