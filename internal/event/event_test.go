package event

import (
	"strings"
	"testing"
	"time"
)

func TestParseBasic(t *testing.T) {
	in := "[14:00:00] 1 1\n[14:27:00] 2 11 60\n[14:50:00] 1 9 boss is too strong\n"
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("want 3 events, got %d", len(got))
	}
	if got[0].Time != 14*time.Hour || got[0].PlayerID != 1 || got[0].EventID != Register {
		t.Errorf("ev0 wrong: %+v", got[0])
	}
	if got[1].EventID != Damage || got[1].Extra != "60" {
		t.Errorf("ev1 wrong: %+v", got[1])
	}
	n, err := got[1].ExtraInt()
	if err != nil || n != 60 {
		t.Errorf("ExtraInt: %d, %v", n, err)
	}
	if got[2].Extra != "boss is too strong" {
		t.Errorf("multi-word extra dropped: %+v", got[2])
	}
}

func TestParseCRLF(t *testing.T) {
	in := "[14:00:00] 1 1\r\n[14:00:01] 1 2\r\n"
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2, got %d", len(got))
	}
}

func TestParseBackwardsTime(t *testing.T) {
	in := "[14:00:01] 1 1\n[14:00:00] 1 2\n"
	if _, err := Parse(strings.NewReader(in)); err == nil {
		t.Error("expected error for backwards time")
	}
}

func TestParseMalformed(t *testing.T) {
	cases := []string{
		"14:00:00 1 1",       // no brackets
		"[14:00:00 1 1",      // no closing bracket
		"[14:00:00] 1",       // missing event id
		"[14:00:00] abc 1",   // bad player id
		"[14:00:00] 1 xyz",   // bad event id
		"[bad] 1 1",          // bad time
	}
	for _, c := range cases {
		if _, err := Parse(strings.NewReader(c)); err == nil {
			t.Errorf("expected error for %q", c)
		}
	}
}

// Empty input is valid — it just produces no events. The dungeon Engine
// handles this gracefully (no players ever appear).
func TestParseEmpty(t *testing.T) {
	cases := []string{
		"",         // truly empty
		"\n",       // single newline
		"\n\n\n",   // blank lines only
		"   \n  \n",
	}
	for _, c := range cases {
		got, err := Parse(strings.NewReader(c))
		if err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", c, err)
		}
		if len(got) != 0 {
			t.Errorf("Parse(%q) expected 0 events, got %d", c, len(got))
		}
	}
}

func TestParseSingleLine(t *testing.T) {
	got, err := Parse(strings.NewReader("[14:00:00] 1 1"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 event, got %d", len(got))
	}
	if got[0].EventID != Register || got[0].PlayerID != 1 {
		t.Errorf("wrong event: %+v", got[0])
	}
}

// Unknown event IDs (outside 1..11) must be rejected at the parser, not
// silently turned into impossible-move events by the FSM. Outgoing IDs
// (31, 32, 33) must never appear in input.
func TestParseUnknownEventID(t *testing.T) {
	cases := []string{
		"[14:00:00] 1 0",     // below valid range
		"[14:00:00] 1 12",    // just above incoming range
		"[14:00:00] 1 31",    // outgoing-only (Disqualified)
		"[14:00:00] 1 33",    // outgoing-only (ImpossibleMov)
		"[14:00:00] 1 999",   // far out
		"[14:00:00] 1 -1",    // negative
	}
	for _, c := range cases {
		if _, err := Parse(strings.NewReader(c)); err == nil {
			t.Errorf("expected error for unknown event id in %q", c)
		}
	}
}

// Events that don't take an ExtraParam must not have one; events that
// require one must have it. Either violation is a malformed input.
func TestParseExtraValidation(t *testing.T) {
	// Events 1-8 must NOT have extra.
	noExtraCases := []string{
		"[14:00:00] 1 1 trailing",   // register with junk
		"[14:00:00] 1 2 hello",      // enter dungeon with junk
		"[14:00:00] 1 3 monster",    // kill monster with junk
		"[14:00:00] 1 4 next",
		"[14:00:00] 1 7 boss dead",
		"[14:00:00] 1 8 bye",
	}
	for _, c := range noExtraCases {
		if _, err := Parse(strings.NewReader(c)); err == nil {
			t.Errorf("expected error for unexpected extra in %q", c)
		}
	}

	// Events 9-11 MUST have extra.
	missingExtraCases := []string{
		"[14:00:00] 1 9",    // cannot continue with no reason
		"[14:00:00] 1 10",   // heal with no amount
		"[14:00:00] 1 11",   // damage with no amount
	}
	for _, c := range missingExtraCases {
		if _, err := Parse(strings.NewReader(c)); err == nil {
			t.Errorf("expected error for missing extra in %q", c)
		}
	}

	// Sanity: valid forms still parse.
	okCases := []string{
		"[14:00:00] 1 9 disconnected from server",
		"[14:00:00] 1 10 25",
		"[14:00:00] 1 11 50",
	}
	for _, c := range okCases {
		if _, err := Parse(strings.NewReader(c)); err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", c, err)
		}
	}
}
